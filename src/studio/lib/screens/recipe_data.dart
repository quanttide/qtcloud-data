import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../api/client.dart';
import '../models/recipe_bundle.dart';
import '../theme.dart';

/// 配方数据页：按配方列出交付包——每条带配方、采集时间、条数、判定进度与能否交付。
///
/// 数据来自 provider 的 `/recipe-bundles`，不是 seed：这一页的数字必须能回到交付包本身。
class RecipeDataScreen extends StatefulWidget {
  final ApiClient? client;

  const RecipeDataScreen({super.key, this.client});

  @override
  State<RecipeDataScreen> createState() => _RecipeDataScreenState();
}

class _RecipeDataScreenState extends State<RecipeDataScreen> {
  late final ApiClient _client = widget.client ?? ApiClient();

  List<RecipeBundleSummary>? _bundles;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final rows = await _client.listRecipeBundles();
      if (!mounted) return;
      setState(() {
        _bundles = rows.map(RecipeBundleSummary.fromJson).toList();
        _error = null;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = '读取交付包失败：$e');
    }
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('配方数据', style: Theme.of(context).textTheme.headlineMedium),
          const SizedBox(height: 4),
          Text(
            '每条配方一次采集打一个交付包：Recipe（契约）+ Dataset（数据）+ 判定。点进去逐条核对原始值。',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: 24),
          Expanded(child: _buildBody()),
        ],
      ),
    );
  }

  Widget _buildBody() {
    if (_error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(_error!, style: const TextStyle(color: Colors.redAccent)),
            const SizedBox(height: 12),
            ElevatedButton(onPressed: _load, child: const Text('重试')),
          ],
        ),
      );
    }
    final bundles = _bundles;
    if (bundles == null) {
      return const Center(child: CircularProgressIndicator());
    }
    if (bundles.isEmpty) {
      return const Center(
        child: Text('还没有交付包：跑一次配方验证后，这里会出现它的 Recipe 与 Dataset'),
      );
    }
    return ListView.separated(
      itemCount: bundles.length,
      separatorBuilder: (context, index) => const SizedBox(height: 12),
      itemBuilder: (context, index) {
        final bundle = bundles[index];
        return Card(
          color: secondaryColor,
          child: InkWell(
            onTap: () => context.go('/recipe-data/${bundle.name}'),
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          bundle.recipe,
                          style: Theme.of(context)
                              .textTheme
                              .titleMedium
                              ?.copyWith(fontWeight: FontWeight.bold),
                        ),
                        const SizedBox(height: 4),
                        Text(
                          '${bundle.generatedAt} · ${bundle.count} 条数据 · 判定 ${bundle.progress}',
                          style: Theme.of(context).textTheme.bodySmall,
                        ),
                        const SizedBox(height: 2),
                        Text(
                          bundle.name,
                          style: Theme.of(context).textTheme.bodySmall,
                        ),
                      ],
                    ),
                  ),
                  Chip(
                    label: Text(
                      bundle.deliverable ? '可交付' : '待审',
                      style: const TextStyle(fontSize: 12),
                    ),
                    backgroundColor: bundle.deliverable
                        ? Colors.greenAccent.withValues(alpha: 0.25)
                        : Colors.orangeAccent.withValues(alpha: 0.25),
                  ),
                ],
              ),
            ),
          ),
        );
      },
    );
  }
}
