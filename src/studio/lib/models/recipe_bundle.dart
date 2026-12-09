/// 交付包数据模型：一条配方的 Recipe（契约原文）+ Dataset（本次采到的数据）+ 判定。
///
/// 数据来自 provider 的 `/recipe-bundles`，是库存侧唯一的事实源；
/// Studio 只读不写，页面上给出的每个数字都能回到包内的原始记录。
library;

/// 列表里的一条交付包摘要。
class RecipeBundleSummary {
  final String name;
  final String recipe;
  final String generatedAt;
  final String progress;
  final int count;
  final String artifactType;
  final int size;

  const RecipeBundleSummary({
    required this.name,
    required this.recipe,
    required this.generatedAt,
    required this.progress,
    required this.count,
    required this.artifactType,
    required this.size,
  });

  factory RecipeBundleSummary.fromJson(Map<String, dynamic> json) =>
      RecipeBundleSummary(
        name: json['name'] as String? ?? '',
        recipe: json['recipe'] as String? ?? '',
        generatedAt: json['generated_at'] as String? ?? '',
        progress: json['progress'] as String? ?? '',
        count: json['count'] as int? ?? 0,
        artifactType: json['artifact_type'] as String? ?? '',
        size: json['size'] as int? ?? 0,
      );

  bool get deliverable => artifactType == 'final_delivery';
}

/// 契约里的一条验收标准（qtdata 契约原文，本端不改写）。
class AcceptanceCriterion {
  final String id;
  final String standard;
  final String check;
  final String evidence;

  const AcceptanceCriterion({
    required this.id,
    required this.standard,
    required this.check,
    required this.evidence,
  });

  factory AcceptanceCriterion.fromJson(Map<String, dynamic> json) =>
      AcceptanceCriterion(
        id: json['id'] as String? ?? '',
        standard: json['standard'] as String? ?? '',
        check: json['check'] as String? ?? '',
        evidence: json['evidence'] as String? ?? '',
      );
}

/// 配方（契约）摘要。
class RecipeContract {
  final String slug;
  final String name;
  final String summary;
  final List<AcceptanceCriterion> acceptance;

  const RecipeContract({
    required this.slug,
    required this.name,
    required this.summary,
    required this.acceptance,
  });

  factory RecipeContract.fromJson(Map<String, dynamic> json) {
    final acceptance = (json['acceptance'] as List<dynamic>? ?? [])
        .map((e) => AcceptanceCriterion.fromJson(e as Map<String, dynamic>))
        .toList();
    return RecipeContract(
      slug: json['slug'] as String? ?? '',
      name: json['name'] as String? ?? '',
      summary: json['summary'] as String? ?? '',
      acceptance: acceptance,
    );
  }
}

/// 一条时间序列点：原始值与解析值都留着，人工可以拿来源页面对。
class DatasetPoint {
  final String period;
  final String indicator;
  final String raw;
  final double? value;
  final String unit;
  final String source;

  const DatasetPoint({
    required this.period,
    required this.indicator,
    required this.raw,
    required this.value,
    required this.unit,
    required this.source,
  });

  factory DatasetPoint.fromJson(Map<String, dynamic> json) => DatasetPoint(
        period: json['period'] as String? ?? '',
        indicator: json['indicator'] as String? ?? '',
        raw: json['raw'] as String? ?? '',
        value: (json['value'] as num?)?.toDouble(),
        unit: json['unit'] as String? ?? '',
        source: json['source'] as String? ?? '',
      );
}

/// 本次采到的数据。
///
/// 两种产出分开装：网页抓取型配方给 records，接口取数型配方给 series（时间序列点），
/// 两者字段同形，页面上一张表列出来。
class RecipeDataset {
  final String recipe;
  final String collectedAt;
  final List<String> keywords;
  final int count;
  final List<DatasetPoint> records;
  final List<DatasetPoint> series;

  const RecipeDataset({
    required this.recipe,
    required this.collectedAt,
    required this.keywords,
    required this.count,
    required this.records,
    required this.series,
  });

  factory RecipeDataset.fromJson(Map<String, dynamic> json) => RecipeDataset(
        recipe: json['recipe'] as String? ?? '',
        collectedAt: json['collected_at'] as String? ?? '',
        keywords: (json['keywords'] as List<dynamic>? ?? [])
            .map((e) => e.toString())
            .toList(),
        count: json['count'] as int? ?? 0,
        records: _points(json['records']),
        series: _points(json['series']),
      );

  static List<DatasetPoint> _points(Object? raw) => (raw as List<dynamic>? ?? [])
      .map((e) => DatasetPoint.fromJson(e as Map<String, dynamic>))
      .toList();

  /// 页面要列的全部数据点：抓取型在前、序列型在后。
  List<DatasetPoint> get points => [...records, ...series];
}

/// 一条判定：标准 id、通过与否、证据（证据里带交付包引用）。
class Judgment {
  final String criterion;
  final bool passed;
  final String evidence;

  const Judgment({
    required this.criterion,
    required this.passed,
    required this.evidence,
  });

  factory Judgment.fromJson(Map<String, dynamic> json) => Judgment(
        criterion: json['criterion'] as String? ?? '',
        passed: json['passed'] as bool? ?? false,
        evidence: json['evidence'] as String? ?? '',
      );
}

/// 包内三份内容：契约、数据、判定。
class RecipeBundle {
  final String name;
  final RecipeContract contract;
  final RecipeDataset dataset;
  final List<Judgment> judgments;
  final String progress;
  final String generatedAt;

  const RecipeBundle({
    required this.name,
    required this.contract,
    required this.dataset,
    required this.judgments,
    required this.progress,
    required this.generatedAt,
  });

  factory RecipeBundle.fromJson(Map<String, dynamic> json) {
    final recipe = json['recipe'] as Map<String, dynamic>? ?? {};
    final manifest = json['manifest'] as Map<String, dynamic>? ?? {};
    return RecipeBundle(
      name: json['name'] as String? ?? '',
      contract: RecipeContract.fromJson(
        recipe['recipe'] as Map<String, dynamic>? ?? {},
      ),
      dataset: RecipeDataset.fromJson(
        json['dataset'] as Map<String, dynamic>? ?? {},
      ),
      judgments: (manifest['judgments'] as List<dynamic>? ?? [])
          .map((e) => Judgment.fromJson(e as Map<String, dynamic>))
          .toList(),
      progress: manifest['progress'] as String? ?? '',
      generatedAt: manifest['generated_at'] as String? ?? '',
    );
  }

  int get passed => judgments.where((j) => j.passed).length;

  bool get allPassed => judgments.isNotEmpty && passed == judgments.length;
}
