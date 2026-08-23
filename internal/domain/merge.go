package domain

func MergeMaps(base, overlay map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		if bm, ok := out[k].(map[string]any); ok {
			if om, ok := v.(map[string]any); ok {
				out[k] = MergeMaps(bm, om)
				continue
			}
		}
		out[k] = v
	}
	return out
}
func MergeTags(base, overlay map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		out[k] = v
	}
	return out
}
func CopyFlag(f Flag) Flag {
	f.Rules = CloneRules(f.Rules)
	if m, ok := f.DefaultValue.(map[string]any); ok {
		f.DefaultValue = MergeMaps(nil, m)
	}
	return f
}
