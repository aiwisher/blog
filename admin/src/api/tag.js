import { request } from "./request";

export function fetchTags() {
  return request("/get_tag_list");
}
