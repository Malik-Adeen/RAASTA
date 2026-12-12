# UML (PlantUML)

All 17 diagrams as `.puml` here, each used in the report; rendered PNG in `rendered/`. They must match the code (graded on consistency).
Big diagrams are split into focused views (max ~12 elements each) so they stay readable.
Colours are the same everywhere: purple = State, green = Factory Method, amber = Adapter, blue = Observer, pink = Strategy, grey = service.

| Diagram | Files | Shows |
|---|---|---|
| Use case | `use-case-1-customer`, `-2-rider`, `-3-dispatcher`, `-4-admin` | One view per actor, FR number on every use case; only implemented use cases are drawn (unbuilt ideas such as pricing settings, hub editing, CSV export and ratings are future work in `02-features.md`, not in the diagrams) |
| Class | `class` (overview), `class-domain`, `class-pattern-state`, `-factory`, `-adapter`, `-strategy`, `-observer` | Overview of layers + one diagram per pattern with real names/file paths from `04-design-patterns.md` |
| Sequence | `sequence-1-book`, `sequence-2-assign-and-status`, `sequence-3-live-tracking` | Book → auto-assign + status update → live tracking |
| Activity | `activity-delivery` | Delivery flow with failed / reschedule / return branches |
| State | `state-parcel` | Parcel state machine (State pattern) |
| Architecture | `architecture` | Event-driven component/deployment view from `03-architecture.md`: handlers → services → bus → subscribers |

Re-render: `java -jar plantuml.jar -tpng -o rendered *.puml` (PlantUML + Graphviz), or without Java, POST each file to Kroki: `curl -X POST --data-binary @f.puml -H "Content-Type: text/plain" https://kroki.io/plantuml/png -o rendered/f.png` (how they were rendered on 3 Dec). Each file is self-contained, so it also pastes into plantuml.com.

Open question for the instructor: three or five UML diagrams? (The PDF lists three but the deliverables table says five.) All five are drawn.
