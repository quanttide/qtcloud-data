import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../api/client.dart';
import '../models/recipe_bundle.dart';
import '../theme.dart';

/// 交付包详情：一页看全 Recipe（契约验收标准）、Dataset（本次数据）、判定与证据。
///
/// 独立校验的落点在这页：
///   - 契约的 standard / check / evidence 原文照登，不改写；
///   - 数据表把「原始值 raw」与「解析值 value」并排，来源与口径逐行给出，人能拿来源页面对；
///   - 判定逐条列出证据，没通过也照登。
class RecipeBundleDetailScreen extends StatefulWidget {
  final String name;
  final ApiClient? client;

  const RecipeBundleDetailScreen({
    super.key,
    required this.name,
    this.client,
  });

  @override
  State<RecipeBundleDetailScreen> createState() =>
      _RecipeBundleDetailScreenState();
}

class _RecipeBundleDetailScreenState extends State<RecipeBundleDetailScreen> {
  late final ApiClient _client = widget.client ?? ApiClient();

  RecipeBundle? _bundle;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final json = await _client.getRecipeBundle(widget.name);
      if (!mounted) return;
      setState(() {
        _bundle = RecipeBundle.fromJson(json);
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
          TextButton.icon(
            onPressed: () => context.go('/recipe-data'),
            icon: const Icon(Icons.arrow_back, size: 16),
            label: const Text('配方数据'),
          ),
          const SizedBox(height: 8),
          Expanded(child: _buildBody()),
        ],
      ),
    );
  }

  Widget _buildBody() {
    if (_error != null) {
      return Center(
        child: Text(_error!, style: const TextStyle(color: Colors.redAccent)),
      );
    }
    final bundle = _bundle;
    if (bundle == null) {
      return const Center(child: CircularProgressIndicator());
    }
    return ListView(
      children: [
        Text(
          bundle.contract.name.isEmpty ? bundle.name : bundle.contract.name,
          style: Theme.of(context).textTheme.headlineMedium,
        ),
        const SizedBox(height: 4),
        Text(
          '${bundle.contract.slug} · 采集于 ${bundle.dataset.collectedAt} · 判定 ${bundle.progress}',
          style: Theme.of(context).textTheme.bodySmall,
        ),
        if (bundle.contract.summary.isNotEmpty) ...[
          const SizedBox(height: 8),
          Text(bundle.contract.summary),
        ],
        const SizedBox(height: 24),
        _sectionTitle('交付结构（契约）'),
        _acceptanceTable(bundle.contract.acceptance),
        const SizedBox(height: 24),
        _sectionTitle('数据（${bundle.dataset.count} 条）'),
        if (bundle.dataset.keywords.isNotEmpty) ...[
          const SizedBox(height: 4),
          Text(
            '口径：${bundle.dataset.keywords.join(' / ')}',
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ],
        const SizedBox(height: 8),
        _datasetTable(bundle.dataset),
        const SizedBox(height: 24),
        _sectionTitle('判定（通过 ${bundle.passed}/${bundle.judgments.length}）'),
        ...bundle.judgments.map(_judgmentRow),
      ],
    );
  }

  Widget _sectionTitle(String text) => Padding(
        padding: const EdgeInsets.only(bottom: 8),
        child: Text(
          text,
          style: Theme.of(
            context,
          ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold),
        ),
      );

  Widget _acceptanceTable(List<AcceptanceCriterion> criteria) {
    if (criteria.isEmpty) {
      return const Text('契约里没有验收标准');
    }
    return _table(
      headers: const ['标准 id', '标准', '怎么判', '留什么证'],
      rows: criteria
          .map(
            (c) => [
              c.id,
              c.standard,
              c.check,
              c.evidence,
            ],
          )
          .toList(),
    );
  }

  Widget _datasetTable(RecipeDataset dataset) {
    if (dataset.records.isEmpty) {
      return Container(
        width: double.infinity,
        padding: const EdgeInsets.all(16),
        decoration: BoxDecoration(
          color: secondaryColor,
          borderRadius: BorderRadius.circular(8),
        ),
        child: const Text(
          '这一轮没有采到数据。原因看下面的判定证据——通常是站点侧拦住了请求，不是契约或实现的问题。',
        ),
      );
    }
    return _table(
      headers: const ['期别', '指标', '原始值', '解析值', '口径', '来源'],
      rows: dataset.records
          .map(
            (r) => [
              r.period,
              r.indicator,
              r.raw,
              r.value?.toString() ?? '—',
              r.unit,
              r.source,
            ],
          )
          .toList(),
    );
  }

  Widget _judgmentRow(Judgment judgment) {
    final color = judgment.passed ? Colors.green : Colors.redAccent;
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 52,
            padding: const EdgeInsets.symmetric(vertical: 2),
            alignment: Alignment.center,
            decoration: BoxDecoration(
              color: color.withValues(alpha: 0.15),
              borderRadius: BorderRadius.circular(4),
            ),
            child: Text(
              judgment.passed ? 'PASS' : 'FAIL',
              style: TextStyle(color: color, fontSize: 12),
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  judgment.criterion,
                  style: const TextStyle(fontWeight: FontWeight.bold),
                ),
                const SizedBox(height: 2),
                Text(
                  judgment.evidence,
                  style: Theme.of(context).textTheme.bodySmall,
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _table({
    required List<String> headers,
    required List<List<String>> rows,
  }) {
    return Container(
      decoration: BoxDecoration(
        color: secondaryColor,
        borderRadius: BorderRadius.circular(8),
      ),
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: DataTable(
          columns: headers
              .map(
                (h) => DataColumn(
                  label: Text(
                    h,
                    style: const TextStyle(fontWeight: FontWeight.bold),
                  ),
                ),
              )
              .toList(),
          rows: rows
              .map(
                (row) => DataRow(
                  cells: row
                      .map(
                        (cell) => DataCell(
                          ConstrainedBox(
                            constraints: const BoxConstraints(maxWidth: 320),
                            child: Text(cell),
                          ),
                        ),
                      )
                      .toList(),
                ),
              )
              .toList(),
        ),
      ),
    );
  }
}
