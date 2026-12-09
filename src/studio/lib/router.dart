import 'package:go_router/go_router.dart';
import 'screens/dashboard.dart';
import 'screens/requirements.dart';
import 'screens/transfer.dart';
import 'screens/jobs.dart';
import 'screens/pipelines.dart';
import 'screens/blueprints.dart';
import 'screens/blueprint_detail.dart';
import 'screens/contracts.dart';
import 'screens/recipe_data.dart';
import 'screens/recipe_bundle_detail.dart';
import 'widgets/layout.dart';

final GoRouter router = GoRouter(
  routes: [
    ShellRoute(
      builder: (context, state, child) => AppLayout(child: child),
      routes: [
        GoRoute(path: '/', builder: (_, __) => const DashboardScreen()),
        GoRoute(
          path: '/requirements',
          builder: (_, __) => const RequirementsScreen(),
        ),
        GoRoute(
          path: '/transfer',
          builder: (_, state) =>
              TransferScreen(initialProvider: state.extra as String?),
        ),
        GoRoute(path: '/jobs', builder: (_, __) => const JobsScreen()),
        GoRoute(
          path: '/pipelines',
          builder: (_, __) => const PipelinesScreen(),
        ),
        GoRoute(
          path: '/blueprints',
          builder: (_, __) => const BlueprintsScreen(),
          routes: [
            GoRoute(
              path: ':id',
              builder: (_, state) => BlueprintDetailScreen(
                id: state.pathParameters['id']!,
              ),
            ),
          ],
        ),
        GoRoute(
          path: '/contracts',
          builder: (_, __) => const ContractsScreen(),
        ),
        GoRoute(
          path: '/recipe-data',
          builder: (_, __) => const RecipeDataScreen(),
          routes: [
            GoRoute(
              path: ':name',
              builder: (_, state) => RecipeBundleDetailScreen(
                name: state.pathParameters['name']!,
              ),
            ),
          ],
        ),
      ],
    ),
  ],
);
