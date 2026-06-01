# RollDex — Frontend (Flutter)

## Stack

| Layer | Package |
|-------|---------|
| State | flutter_riverpod 2.x + riverpod_generator (codegen) |
| Navigation | go_router 14.x |
| HTTP | dio 5.x |
| Token storage | flutter_secure_storage |
| Data classes | freezed 3.x + json_serializable |
| Fonts | google_fonts (Inter + JetBrains Mono) |

## Folder Structure

```
lib/
├── core/
│   ├── theme/        app_theme.dart — colors, typography, ThemeData
│   ├── router/       router.dart — go_router config + auth redirect
│   ├── api/          api_client.dart — Dio instance + JWT interceptor
│   └── auth/         auth_provider.dart — auth state, token storage
├── features/
│   ├── auth/
│   │   └── presentation/   login_screen.dart, register_screen.dart
│   ├── catalog/
│   │   └── presentation/   catalog_screen.dart, technique_sheet.dart
│   ├── training/
│   │   └── presentation/   training_screen.dart, session_sheet.dart
│   ├── gameplan/
│   │   └── presentation/   gameplan_screen.dart
│   └── nemesis/
│       └── presentation/   nemesis_screen.dart
└── shared/
    └── widgets/      rd_button.dart, rd_chip.dart, rd_card.dart,
                      rd_sheet.dart, mastery_slider.dart, rd_icon.dart
```

## Design System (from RollDex Minimalist)

```dart
// Colors
background: Color(0xFFF9F9FB)
surface:    Color(0xFFFFFFFF)
onBg:       Color(0xFF0F172A)
accent:     Color(0xFF7C3AED)   // purple
accentMuted:Color(0xFF6D28D9)
border:     Color(0xFFE2E8F0)
muted:      Color(0xFF94A3B8)

// Fonts
display: Inter (weights: 400, 500, 600, 700)
mono:    JetBrains Mono (weights: 400, 500, 600)

// Mastery states
concept:   Color(0xFF94A3B8)   // grey
drilled:   Color(0xFF10B981)   // green
matLegal:  Color(0xFF7C3AED)   // purple/gold
```

## Key Conventions

### Riverpod providers
```dart
// Always use @riverpod annotation (codegen), never manual providers
@riverpod
Future<List<Position>> positions(Ref ref) async { ... }

// In widget: ref.watch(positionsProvider)
```

### Navigation (go_router)
```dart
// Named routes — always use GoRouter.of(context).goNamed(...)
// Never Navigator.push() directly
context.goNamed(AppRoutes.login);
context.goNamed(AppRoutes.session, pathParameters: {'id': id});
```

### API calls
```dart
// Always in a Riverpod provider/notifier — never directly in a widget
// Dio instance injected via apiClientProvider
final dio = ref.read(apiClientProvider);
final res = await dio.get('/sessions');
```

### Shared widgets naming
All shared widgets are prefixed `Rd` to avoid Material conflicts:
- `RdButton` (primary / ghost / danger kinds)
- `RdChip` (with tone: default / accent / green / red)
- `RdCard`
- `RdSheet` (bottom modal)
- `MasterySlider` (3-state: concept / drilled / mat_legal)

## Running

```powershell
# From bjjapp/frontend/
flutter run                    # picks first connected device
flutter run -d chrome          # web (for fast iteration)
flutter run -d emulator-5554   # specific emulator
```

## Code Generation

```powershell
# Run after modifying any @freezed or @riverpod annotated files
flutter pub run build_runner build --delete-conflicting-outputs

# Watch mode during development
flutter pub run build_runner watch --delete-conflicting-outputs
```

## Custom Commands

| Command | Description |
|---------|-------------|
| `/new-feature` | Scaffold backend feature (Go) |
| `/add-screen <name>` | Add new screen to a feature |
