// UI-only localizer; accepts plain text, never modifies character data.
export const VERSION = 1;
export const PREFERENCE_KEY = "hb.locale.v1";
export const BUNDLE_KEY = "hb.localization.v1";
const supported = value => value === "ru" || value === "en";
const own = (map, key) => Object.hasOwn(map, key);
const read = (storage, key) => {
  try { return storage?.getItem(key) ?? null; } catch { return null; }
};
const write = (storage, key, value) => {
  try { storage?.setItem(key, value); } catch { /* private mode / quota */ }
};
export function chooseLocale(storage, languages = []) {
  const saved = read(storage, PREFERENCE_KEY);
  if (supported(saved)) return saved;
  for (const language of languages) {
    const base = String(language).toLowerCase().split("-")[0];
    if (supported(base)) return base;
  }
  return "en";
}
function validate(bundle, locale) {
  if (bundle?.version !== VERSION || bundle?.locale !== locale) throw new Error("localization_version");
  for (const kind of ["ui", "content"]) {
    const map = bundle[kind];
    if (!map || Array.isArray(map) || typeof map !== "object" || Object.keys(map).length === 0 ||
        Object.values(map).some(value => typeof value !== "string" || !value.trim())) {
      throw new Error("localization_resource");
    }
  }
  return bundle;
}
function validatePair(pair) {
  return { en: validate(pair?.en, "en"), ru: validate(pair?.ru, "ru") };
}
// Cache both complete bundles together. No partial-language update on failure.
export async function loadBundles(fetcher, storage) {
  try {
    const [en, ru] = await Promise.all(["en", "ru"].map(async locale => {
      const response = await fetcher("/api/i18n/v1/" + locale);
      if (!response.ok) throw new Error("localization_network");
      return response.json();
    }));
    const pair = validatePair({en, ru});
    write(storage, BUNDLE_KEY, JSON.stringify(pair));
    return pair;
  } catch {
    const saved = read(storage, BUNDLE_KEY);
    if (saved !== null) return validatePair(JSON.parse(saved));
    throw new Error("localization_unavailable");
  }
}
export function contentKey(profile, catalog, version, kind, id, field = "name") {
  const parts = [profile?.systemId, profile?.editionId, profile?.rulesetVersion, catalog, version, kind, id, field];
  if (!parts.every(part => typeof part === "string" && /^[a-z0-9][a-z0-9_-]*$/.test(part))) {
    throw new Error("localization_key");
  }
  return parts.join("/");
}
export function createLocalizer(input, {storage, languages = [], onMissing = () => {}} = {}) {
  const bundles = validatePair(input);
  let locale = chooseLocale(storage, languages);
  const subscribers = new Set();
  function lookup(kind, key) {
    if (own(bundles[locale][kind], key)) return bundles[locale][kind][key];
    onMissing({locale, kind, key});
    if (own(bundles.en[kind], key)) return bundles.en[kind][key];
    return null;
  }
  return {
    get locale() { return locale; },
    setLocale(next) {
      if (!supported(next)) throw new Error("localization_locale");
      write(storage, PREFERENCE_KEY, next);
      if (next === locale) return;
      locale = next;
      for (const listener of subscribers) listener(locale);
    },
    subscribe(listener) {
      subscribers.add(listener);
      return () => subscribers.delete(listener);
    },
    t(key, args = {}) {
      const template = lookup("ui", key);
      if (template === null) return key;
      return template.replace(/\{([a-zA-Z][a-zA-Z0-9_]*)\}/g, (_, name) => {
        if (!own(args, name)) throw new Error("localization_parameter:" + name);
        return String(args[name]);
      });
    },
    hasContent(profile, catalog, version, kind, id, field = "name") {
      return own(bundles[locale].content, contentKey(profile, catalog, version, kind, id, field));
    },
    content(profile, catalog, version, kind, id, field = "name", original = "") {
      const key = contentKey(profile, catalog, version, kind, id, field);
      return lookup("content", key) ?? (original || key);
    },
    // Search only caller-selected exact catalog/kind. Results return stable
    // IDs and localized labels; the query may use either language.
    search(profile, catalog, version, kind, query) {
      const prefix = contentKey(profile, catalog, version, kind, "placeholder", "name").split("/").slice(0, -2).join("/") + "/";
      const normalize = value => String(value).normalize("NFKC").toLowerCase().replace(/ё/g, "е").trim().replace(/\s+/g, " ");
      const tokens = normalize(query).split(" ").filter(Boolean);
      const candidates = new Set([...Object.keys(bundles.en.content), ...Object.keys(bundles.ru.content)]);
      const matches = [];
      for (const key of candidates) {
        if (!key.startsWith(prefix) || !key.endsWith("/name")) continue;
        const id = key.slice(prefix.length, -"/name".length);
        if (!id || id.includes("/")) continue;
        const names = [bundles.en.content[key], bundles.ru.content[key]].filter(Boolean).map(normalize);
        if (!names.some(name => tokens.every(token => name.includes(token)))) continue;
        matches.push({id, label: lookup("content", key) ?? id});
      }
      const collator = new Intl.Collator(locale, {sensitivity:"base"});
      return matches.sort((a, b) => collator.compare(a.label, b.label) || (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));
    },
    number(value, options = {}) {
      // BigInt preserves exact decimal wire integers, even above 2^53.
      const number = typeof value === "string" && /^-?(0|[1-9][0-9]*)$/.test(value) ? BigInt(value) : value;
      return new Intl.NumberFormat(locale, options).format(number);
    },
    plural(value, forms) {
      const category = new Intl.PluralRules(locale).select(value);
      return forms[category] ?? forms.other;
    },
  };
}
