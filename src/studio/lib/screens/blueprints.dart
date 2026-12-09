import 'package:flutter/material.dart';
import '../api/client.dart';
import '../models/recipe.dart';
import '../theme.dart';

/// 蓝图页：每条配方的数据流步骤，按执行顺序列出。
///
/// 数据来自 provider 的 `/recipes`（那边从档案目录的 blueprint.json 读），不读 seed。
class BlueprintsScreen extends StatefulWidget {
  final ApiClient? client;

  const BlueprintsScreen({super.key, this.client});

  @override
  State<BlueprintsScreen> createState() => _BlueprintsScreenState();
}

class _BlueprintsScreenState extends State<BlueprintsScreen> {
  late final ApiClient _client = widget.client ?? ApiClient();

  List<Recipe>? _recipes;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final rows = await _client.listRecipes();
      if (!mounted) return;
      setState(() {
        _recipes = rows.map(Recipe.fromJson).toList();
        _error = null;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = '读取蓝图失败：$e');
    }
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('蓝图', style: Theme.of(context).textTheme.headlineMedium),
          const SizedBox(height: 4),
          Text(
            '每条配方的数据流：从哪来、经过哪几步、每步产出什么。步骤顺序即执行顺序。',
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
    final recipes = _recipes;
    if (recipes == null) {
      return const Center(child: CircularProgressIndicator());
    }
    if (recipes.isEmpty) {
      return const Center(
        child: Text('还没有配方：在档案目录里建一个配方目录，这里就会出现它的蓝图'),
      );
    }
    return ListView.separated(
      itemCount: recipes.length,
      separatorBuilder: (context, index) => const SizedBox(height: 12),
      itemBuilder: (context, index) => _BlueprintCard(recipe: recipes[index]),
    );
  }
}

class _BlueprintCard extends StatelessWidget {
  final Recipe recipe;
  const _BlueprintCard({required this.recipe});

  @override
  Widget build(BuildContext context) {
    return Card(
      color: secondaryColor,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              recipe.blueprintName.isEmpty ? recipe.name : recipe.blueprintName,
              style: const TextStyle(fontSize: 16, fontWeight: FontWeight.bold),
            ),
            const SizedBox(height: 4),
            Text(
              '配方 ${recipe.slug} · 契约 ${recipe.contract.isEmpty ? '—' : recipe.contract} · ${recipe.steps.length} 步',
              style: const TextStyle(fontSize: 12, color: Colors.grey),
            ),
            const SizedBox(height: 12),
            if (recipe.steps.isEmpty)
              const Text('这条配方没有可跑的数据流', style: TextStyle(fontSize: 13))
            else
              ...recipe.steps.asMap().entries.map((entry) {
                final index = entry.key;
                final step = entry.value;
                return Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Container(
                        width: 22,
                        height: 22,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(
                          color: Colors.blue.shade900,
                          borderRadius: BorderRadius.circular(11),
                        ),
                        child: Text(
                          '${index + 1}',
                          style: const TextStyle(fontSize: 12),
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              step.name,
                              style: const TextStyle(fontWeight: FontWeight.bold),
                            ),
                            if (step.description.isNotEmpty)
                              Text(
                                step.description,
                                style: const TextStyle(fontSize: 13),
                              ),
                            if (step.expectation.isNotEmpty)
                              Text(
                                '预期：${step.expectation}',
                                style: const TextStyle(
                                  fontSize: 12,
                                  color: Colors.grey,
                                ),
                              ),
                          ],
                        ),
                      ),
                    ],
                  ),
                );
              }),
          ],
        ),
      ),
    );
  }
}
