package parser

import "fmt"

// ResponseFunc returns the response writing operation for the property.
func (p Property) ResponseFunc() ResponseFunc {
	if p.IsResponseCookie() {
		return p.ResponseFuncCookie()
	}

	return p.ResponseFuncFor(p.tag.Type)
}

// ResponseFuncHeader writes the property to a response header.
func (p Property) ResponseFuncHeader() ResponseFunc {
	if p.value.kind == KindOther {
		return ResponseCommentFunc("websrv: unsupported type %s for %s", p.TypeName(), p.FieldName)
	}

	if p.value.kind == KindTime {
		format, ok := p.tag.TimeLayout()
		if !ok {
			return ResponseCommentFunc("websrv: %s requires timeFormat or timeFormatRaw", p.FieldName)
		}

		value := "r." + p.FieldName
		if p.value.pointer {
			value = "*" + value
		}

		helper := "httpx.SetRespHeaderTime"
		if p.value.nullType != "" {
			helper = "httpx.SetRespHeaderNullTime"
		}

		return p.responseGuard(fmt.Sprintf(
			"%s(w, %q, %s, %s)",
			helper,
			p.ParamName,
			value,
			format,
		))
	}

	helper, value, ok := p.responseHeaderValue()
	if !ok {
		return ResponseCommentFunc("websrv: unsupported type %s for %s", p.TypeName(), p.FieldName)
	}

	return p.responseGuard(fmt.Sprintf("%s(w, %q, %s)", helper, p.ParamName, value))
}

// ResponseFuncCookie writes the property as a response cookie.
func (p Property) ResponseFuncCookie() ResponseFunc {
	if p.IsResponseCookie() {
		if p.value.pointer {
			return p.responseGuard(fmt.Sprintf("http.SetCookie(w, r.%s)", p.FieldName))
		}

		return NewResponseFunc(fmt.Sprintf("http.SetCookie(w, &r.%s)", p.FieldName))
	}

	if p.value.nullType != "" {
		return ResponseCommentFunc("websrv: null type %s is not supported for response cookie %s", p.TypeName(), p.FieldName)
	}

	value := "r." + p.FieldName
	if p.value.pointer {
		value = "*" + value
	}

	switch p.value.kind {
	case KindString:
		if p.value.named {
			value = "string(" + value + ")"
		}
	case KindTime:
		format, ok := p.tag.TimeLayout()
		if !ok {
			return ResponseCommentFunc("websrv: %s requires timeFormat or timeFormatRaw", p.FieldName)
		}

		if p.value.pointer {
			value = "(" + value + ")"
		}

		value += ".Format(" + format + ")"
	default:
		return ResponseCommentFunc("websrv: unsupported cookie type %s for %s", p.TypeName(), p.FieldName)
	}

	return p.responseGuard(fmt.Sprintf(
		"http.SetCookie(w, &http.Cookie{Name: %q, Value: %s})",
		p.ParamName,
		value,
	))
}

// ResponseFuncFor returns the response writing operation for tag.
func (p Property) ResponseFuncFor(tag TagType) ResponseFunc {
	switch tag {
	case TagTypeHeader:
		return p.ResponseFuncHeader()
	case TagTypeCookie:
		return p.ResponseFuncCookie()
	default:
		return ResponseCommentFunc("websrv: unsupported response tag %q for %s", tag, p.FieldName)
	}
}

// IsResponseCookie reports whether the property is an http.Cookie value.
func (p Property) IsResponseCookie() bool {
	return IsHTTPCookieType(p.GoType)
}

func (p Property) responseHeaderValue() (string, string, bool) {
	value := "r." + p.FieldName
	if p.value.pointer {
		value = "*" + value
	}

	if p.value.nullType != "" {
		suffix := p.value.RequestSuffix()
		if p.value.kind == KindString {
			suffix = "String"
		}

		return "httpx.SetRespHeaderNull" + suffix, value, true
	}

	helper, cast := "", ""

	switch p.value.kind {
	case KindString:
		helper, cast = "httpx.SetRespHeader", "string"
	case KindBool:
		helper, cast = "httpx.SetRespHeaderBool", "bool"
	case KindInt:
		helper, cast = "httpx.SetRespHeaderInt", "int"
	case KindInt8:
		helper, cast = "httpx.SetRespHeaderInt8", "int8"
	case KindInt16:
		helper, cast = "httpx.SetRespHeaderInt16", "int16"
	case KindInt32:
		helper, cast = "httpx.SetRespHeaderInt32", "int32"
	case KindInt64:
		helper, cast = "httpx.SetRespHeaderInt64", "int64"
	case KindUint:
		helper, cast = "httpx.SetRespHeaderUint", "uint"
	case KindUint8:
		helper, cast = "httpx.SetRespHeaderUint8", "uint8"
	case KindUint16:
		helper, cast = "httpx.SetRespHeaderUint16", "uint16"
	case KindUint32:
		helper, cast = "httpx.SetRespHeaderUint32", "uint32"
	case KindUint64:
		helper, cast = "httpx.SetRespHeaderUint64", "uint64"
	case KindFloat32:
		helper, cast = "httpx.SetRespHeaderFloat32", "float32"
	case KindFloat64:
		helper, cast = "httpx.SetRespHeaderFloat64", "float64"
	case KindUUID:
		helper = "httpx.SetRespHeaderUUID"
	default:
		return "", "", false
	}

	if p.value.named && cast != "" {
		value = cast + "(" + value + ")"
	}

	return helper, value, true
}

func (p Property) responseGuard(call string) ResponseFunc {
	if !p.value.pointer {
		return NewResponseFunc(call)
	}

	return NewResponseFunc(
		fmt.Sprintf("if r.%s != nil {", p.FieldName),
		"\t"+call,
		"}",
	)
}
