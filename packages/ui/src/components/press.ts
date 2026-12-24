/**
 * The touch of the design: a pressable sinks under the finger and springs back. With reduced motion
 * only the colours change. Not part of the public API.
 */
export const press = [
  '[transition:scale_var(--area-m-3)_var(--area-m-ressort-vif),translate_var(--area-m-3)_var(--area-m-ressort-vif),background-color_var(--area-m-2)_var(--area-m-sortie),box-shadow_var(--area-m-2)_var(--area-m-sortie),color_var(--area-m-2)_var(--area-m-sortie)]',
  'motion-safe:pressed:scale-[0.955] pressed:[transition-duration:var(--area-m-1)]',
].join(' ');
