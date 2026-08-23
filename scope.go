package handovertoken

// SubjectScope 描述主题命名空间。
type SubjectScope struct {
	Namespace string
	Resource  string
}

func ParseSubjectScope(subject string) SubjectScope {
	for i := 0; i < len(subject); i++ {
		if subject[i] != '/' {
			continue
		}
		return SubjectScope{Namespace: subject[:i], Resource: subject[i+1:]}
	}
	return SubjectScope{Namespace: subject}
}

func (sc SubjectScope) String() string {
	if sc.Resource == "" {
		return sc.Namespace
	}
	return sc.Namespace + "/" + sc.Resource
}

func SubjectMatches(subject, prefix string) bool {
	if prefix == "" {
		return true
	}
	if len(subject) < len(prefix) {
		return false
	}
	if subject[:len(prefix)] != prefix {
		return false
	}
	if len(subject) == len(prefix) {
		return true
	}
	return subject[len(prefix)] == '/'
}
