/// 配方数据模型：从数据云 provider 的 `/recipes` 取，不再读 seed。
///
/// 契约字段与蓝图步骤都在一条配方里：那边从档案目录（`contract.json` / `blueprint.json`）读，
/// 本端只做展示，不内置内容。
class RecipeField {
  final String name;
  final String type;
  final String doc;

  /// 输入侧：格式要求、值域、必填/可选
  final String constraint;

  /// 输出侧：去重率、空值率、精度
  final String guarantee;

  const RecipeField({
    required this.name,
    required this.type,
    required this.doc,
    required this.constraint,
    required this.guarantee,
  });

  factory RecipeField.fromJson(Map<String, dynamic> json) => RecipeField(
    name: json['name'] as String? ?? '',
    type: json['type'] as String? ?? '',
    doc: json['doc'] as String? ?? '',
    constraint: json['constraint'] as String? ?? '',
    guarantee: json['guarantee'] as String? ?? '',
  );

  bool get required => constraint.isNotEmpty;
}

/// 一条验收标准（qtdata 契约原文照登，不改写）
class RecipeCriterion {
  final String id;
  final String standard;
  final String check;
  final String evidence;

  const RecipeCriterion({
    required this.id,
    required this.standard,
    required this.check,
    required this.evidence,
  });

  factory RecipeCriterion.fromJson(Map<String, dynamic> json) =>
      RecipeCriterion(
        id: json['id'] as String? ?? '',
        standard: json['standard'] as String? ?? '',
        check: json['check'] as String? ?? '',
        evidence: json['evidence'] as String? ?? '',
      );
}

/// 蓝图里的一步
class RecipeStep {
  final String name;
  final String description;
  final String expectation;

  const RecipeStep({
    required this.name,
    required this.description,
    required this.expectation,
  });

  factory RecipeStep.fromJson(Map<String, dynamic> json) => RecipeStep(
    name: json['name'] as String? ?? '',
    description: json['description'] as String? ?? '',
    expectation: json['expectation'] as String? ?? '',
  );
}

/// 一条配方：定位、契约（输入输出 + 验收标准）、蓝图步骤
class Recipe {
  final String slug;
  final String name;
  final String belongsTo;
  final String status;
  final String summary;

  /// 契约名，蓝图按它引用
  final String contract;
  final List<RecipeCriterion> acceptance;
  final List<RecipeField> input;
  final List<RecipeField> output;

  /// 蓝图名与步骤；没有蓝图时为空
  final String blueprintName;
  final List<RecipeStep> steps;

  /// 已有交付包条数
  final int bundles;

  const Recipe({
    required this.slug,
    required this.name,
    required this.belongsTo,
    required this.status,
    required this.summary,
    required this.contract,
    required this.acceptance,
    required this.input,
    required this.output,
    required this.blueprintName,
    required this.steps,
    required this.bundles,
  });

  factory Recipe.fromJson(Map<String, dynamic> json) {
    final recipe = json['recipe'] as Map<String, dynamic>? ?? const {};
    final blueprint = json['blueprint'] as Map<String, dynamic>?;
    List<T> list<T>(Object? raw, T Function(Map<String, dynamic>) parse) =>
        (raw as List<dynamic>? ?? const [])
            .map((e) => parse(e as Map<String, dynamic>))
            .toList();

    return Recipe(
      slug: recipe['slug'] as String? ?? '',
      name: recipe['name'] as String? ?? '',
      belongsTo: recipe['belongsTo'] as String? ?? '',
      status: recipe['status'] as String? ?? 'wip',
      summary: recipe['summary'] as String? ?? '',
      contract: recipe['contract'] as String? ?? '',
      acceptance: list(recipe['acceptance'], RecipeCriterion.fromJson),
      input: list(recipe['input'], RecipeField.fromJson),
      output: list(recipe['output'], RecipeField.fromJson),
      blueprintName: blueprint?['name'] as String? ?? '',
      steps: blueprint == null
          ? const []
          : list(blueprint['steps'], RecipeStep.fromJson),
      bundles: json['bundles'] as int? ?? 0,
    );
  }

  /// 契约字段总数：输入加输出
  int get fieldCount => input.length + output.length;
}
