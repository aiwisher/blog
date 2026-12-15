import { request } from "./request";

export function fetchCategories() {
  return request("/get_category_list");
}
