workspace "Hero Builder" "Target architecture, HB-011" {
    model {
        player = person "Player" "Uses character sheets on mobile or desktop."
        google = softwareSystem "Google Identity" "External OpenID Connect provider."
        hb = softwareSystem "Hero Builder" {
            browser = container "Web client / PWA" "Character sheet, editor, offline command queue; planned." "React / TypeScript"
            wasm = container "Local rules runtime" "Same Go rules and deterministic command logic, compiled for the browser; pending spike." "Go / WebAssembly"
            local = container "Local store" "Versioned local snapshots, revisions and pending operations." "IndexedDB"
            api = container "Application server" "Authorization, commands, validation, rule execution, REST API." "Go"
            db = container "Server store" "Users, identities, sessions, character aggregate, revision and operation receipts." "PostgreSQL"
        }
        player -> browser "Uses"
        browser -> wasm "Calls shared rules" "Versioned DTO"
        browser -> local "Reads and atomically saves local data"
        browser -> api "Reads / executes commands when online" "HTTPS / JSON"
        api -> db "Transactional storage" "SQL"
        player -> google "Signs in when choosing cloud account"
        api -> google "Verifies identity through OIDC" "HTTPS"
    }
    views {
        systemContext hb "Context" {
            include *
            autolayout lr
        }
        container hb "Containers" {
            include *
            autolayout lr
        }
    }
}
