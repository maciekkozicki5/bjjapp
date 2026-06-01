import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';
import '../../app_shell.dart';
import '../../features/catalog/presentation/catalog_screen.dart';
import '../../features/gameplan/presentation/gameplan_screen.dart';
import '../../features/nemesis/presentation/nemesis_screen.dart';
import '../../features/training/presentation/training_screen.dart';

part 'router.g.dart';

@riverpod
GoRouter router(Ref ref) {
  return GoRouter(
    initialLocation: '/skill-tree',
    routes: [
      StatefulShellRoute.indexedStack(
        builder: (context, state, shell) => AppShell(shell: shell),
        branches: [
          StatefulShellBranch(routes: [
            GoRoute(path: '/skill-tree', builder: (context, state) => const CatalogScreen()),
          ]),
          StatefulShellBranch(routes: [
            GoRoute(path: '/training', builder: (context, state) => const TrainingScreen()),
          ]),
          StatefulShellBranch(routes: [
            GoRoute(path: '/gameplan', builder: (context, state) => const GameplanScreen()),
          ]),
          StatefulShellBranch(routes: [
            GoRoute(path: '/nemesis', builder: (context, state) => const NemesisScreen()),
          ]),
        ],
      ),
    ],
  );
}
