/** One card tag (Nhóm) from GET /api/tags, for example `offering` "Lễ vật" (EFX-058). */
export interface Tag {
  id: string;
  label: string;
  /** English label (`label_en`); absent from older servers. */
  label_en?: string;
}
