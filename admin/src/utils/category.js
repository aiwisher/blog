// 把扁平分类列表按 parent_id 计算层级深度，返回带缩进 label 的下拉选项。
export function buildCategoryOptions(categories) {
  const byId = new Map(categories.map((item) => [item.id, item]));
  const depthOf = (item) => {
    let depth = 0;
    let current = item;
    const seen = new Set();
    while (current && current.parent_id > 0 && !seen.has(current.id)) {
      seen.add(current.id);
      const parent = byId.get(current.parent_id);
      if (!parent) {
        break;
      }
      depth += 1;
      current = parent;
    }
    return depth;
  };
  return categories.map((item) => ({
    label: `${"　".repeat(depthOf(item))}${item.name}`,
    value: item.id,
  }));
}
