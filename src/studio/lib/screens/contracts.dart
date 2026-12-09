import 'package:flutter/material.dart';
import '../api/client.dart';
import '../models/recipe.dart';
import '../theme.dart';

/// 契约页：每条配方的交付结构——输入字段、输出字段与验收标准。
///
/// 数据来自 provider 的 `/recipes`（那边从档案目录的 contract.json 读），不读 seed。
class ContractsScreen extends StatefulWidget {
  final ApiClient? client;

  const ContractsScreen({super.key, this.client});

  @override
  State<ContractsScreen> createState() => _ContractsScreenState();
}

class _ContractsScreenState extends State<ContractsScreen> {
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
      setState(() => _error = '读取契约失败：$e');
    }
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('契约', style: Theme.of(context).textTheme.headlineMedium),
          const SizedBox(height: 4),
          Text(
            '每条配方交付什么结构：输入约束、输出承诺与验收标准，都来自档案原文。',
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
        child: Text('还没有配方：在档案目录里建一个配方目录，这里就会出现它的契约'),
      );
    }
    return ListView.separated(
      itemCount: recipes.length,
      separatorBuilder: (context, index) => const SizedBox(height: 12),
      itemBuilder: (context, index) => _ContractCard(recipe: recipes[index]),
    );
  }
}

class _ContractCard extends StatelessWidget {
  final Recipe recipe;
  const _ContractCard({required this.recipe});

  @override
  Widget build(BuildContext context) {
    return Card(
      color: secondaryColor,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    recipe.name,
                    style: const TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                ),
                Text(
                  recipe.contract.isEmpty ? '未命名契约' : recipe.contract,
                  style: const TextStyle(fontSize: 12, color: Colors.grey),
                ),
              ],
            ),
            const SizedBox(height: 4),
            Text(
              '${recipe.slug} · ${recipe.fieldCount} 个字段 · ${recipe.acceptance.length} 条验收标准',
              style: const TextStyle(fontSize: 12, color: Colors.grey),
            ),
            if (recipe.input.isNotEmpty) ...[
              const SizedBox(height: 12),
              _FieldTable(title: '输入', fields: recipe.input),
            ],
            if (recipe.output.isNotEmpty) ...[
              const SizedBox(height: 12),
              _FieldTable(title: '输出', fields: recipe.output),
            ],
            if (recipe.acceptance.isNotEmpty) ...[
              const SizedBox(height: 12),
              const Text('验收标准', style: TextStyle(fontWeight: FontWeight.bold)),
              const SizedBox(height: 4),
              ...recipe.acceptance.map(
                (criterion) => Padding(
                  padding: const EdgeInsets.only(bottom: 6),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        '${criterion.id} · ${criterion.standard}',
                        style: const TextStyle(fontSize: 13),
                      ),
                      if (criterion.check.isNotEmpty)
                        Text(
                          '怎么判：${criterion.check}',
                          style: const TextStyle(
                            fontSize: 12,
                            color: Colors.grey,
                          ),
                        ),
                    ],
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _FieldTable extends StatelessWidget {
  final String title;
  final List<RecipeField> fields;

  const _FieldTable({required this.title, required this.fields});

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title, style: const TextStyle(fontWeight: FontWeight.bold)),
        const SizedBox(height: 4),
        Table(
          border: TableBorder.all(color: Colors.white12),
          columnWidths: const {
            0: FlexColumnWidth(2),
            1: FlexColumnWidth(1),
            2: FlexColumnWidth(4),
            3: FlexColumnWidth(3),
          },
          children: [
            TableRow(
              children: [
                _cell('字段', bold: true),
                _cell('类型', bold: true),
                _cell('含义', bold: true),
                _cell(title == '输入' ? '约束' : '承诺', bold: true),
              ],
            ),
            ...fields.map(
              (field) => TableRow(
                children: [
                  _cell(field.name),
                  _cell(field.type),
                  _cell(field.doc),
                  _cell(
                    title == '输入' ? field.constraint : field.guarantee,
                  ),
                ],
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _cell(String text, {bool bold = false}) => Padding(
    padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 4),
    child: Text(
      text.isEmpty ? '—' : text,
      style: TextStyle(
        fontSize: 12,
        fontWeight: bold ? FontWeight.bold : FontWeight.normal,
      ),
    ),
  );
}
