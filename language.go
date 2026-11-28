package whatsthis

import (
	"strings"

	"golang.org/x/text/language"
)

// releaseLanguageToken keeps recognition context separate from language identity.
// Full names can be title words; codes and affixed release markers are stronger.
// Subtitle markers (VOSTFR, SweSub, ESubs) name a subtitle language.
type releaseLanguageToken struct {
	tag      language.Tag
	fullName bool
	subtitle bool
}

func (l releaseLanguageToken) valid() bool {
	return l.tag != language.Und
}

// This is a release vocabulary, not a general language-code parser. Accepting
// arbitrary ISO codes would also interpret codecs (AAC, AVC), source labels,
// title words and group names as languages.
var releaseLanguageTokens = func() map[string]releaseLanguageToken {
	tokens := make(map[string]releaseLanguageToken)
	for _, entry := range []struct {
		tag     language.Tag
		name    string
		aliases string
	}{
		{language.English, "english", "eng en"},
		{language.Italian, "italian", "ita it"},
		{language.Russian, "russian", "rus ru"},
		{language.Ukrainian, "ukrainian", "ukr uk"},
		{language.German, "german", "ger deu de"},
		// French version markers: VF/VFF/VFI/VFQ dubs, VF2 (two French dubs) and
		// VOQ (original Quebec audio). VOF is also a Latin-American tag.
		{language.French, "french", "fre fra fr vf vff vfi vfq vf2 voq"},
		{language.Spanish, "spanish", "spa es"},
		{language.Portuguese, "portuguese", "por pt"},
		{language.Polish, "polish", "pol pl"},
		{language.Japanese, "japanese", "jpn jap ja"},
		{language.Korean, "korean", "kor ko"},
		{language.Chinese, "chinese", "chi zho zh"},
		{language.SimplifiedChinese, "", "chs"},
		{language.TraditionalChinese, "", "cht"},
		// HI marks hearing-impaired subtitles (YIFY+HI), not Hindi.
		{language.Hindi, "hindi", "hin"},
		{language.Turkish, "turkish", "tur"},
		{language.Dutch, "dutch", "dut nld"},
		{language.Swedish, "swedish", "swe"},
		{language.Danish, "danish", "dan"},
		{language.Finnish, "finnish", "fin"},
		{language.Czech, "czech", "cze ces"},
		{language.Slovak, "slovak", "slo slk"},
		{language.Hungarian, "hungarian", "hun"},
		{language.Greek, "greek", "gre ell"},
		{language.Hebrew, "hebrew", "heb"},
		{language.Arabic, "arabic", "ara"},
		{language.Thai, "thai", "tha"},
		{language.Vietnamese, "vietnamese", "vie"},
		{language.Indonesian, "indonesian", "ind"},
		{language.Romanian, "romanian", "rum ron"},
		{language.Bulgarian, "bulgarian", "bul"},
		{language.Croatian, "croatian", "hrv"},
		{language.Serbian, "serbian", "srp"},
		{language.Slovenian, "slovenian", "slv"},
		{language.Estonian, "estonian", "est"},
		{language.Latvian, "latvian", "lav"},
		{language.Lithuanian, "lithuanian", "lit"},
		{language.Icelandic, "icelandic", "isl"},
		{language.Persian, "persian", ""},
	} {
		if entry.name != "" {
			tokens[entry.name] = releaseLanguageToken{tag: entry.tag, fullName: true}
		}
		for _, alias := range strings.Fields(entry.aliases) {
			tokens[alias] = releaseLanguageToken{tag: entry.tag}
		}
	}
	tokens["esubs"] = releaseLanguageToken{tag: language.English, subtitle: true}
	return tokens
}()

// lookupReleaseLanguage handles explicit language tags, including subtitle
// affixes (VOSTFR, SweSub) and the TRUEFRENCH audio-language marker.
// Callers supply lowercase tokens. An unrecognized token has the zero value.
func lookupReleaseLanguage(token string) releaseLanguageToken {
	if lang, ok := releaseLanguageTokens[token]; ok {
		return lang
	}
	for _, prefix := range []string{"vost", "true"} {
		if rest, ok := strings.CutPrefix(token, prefix); ok {
			if lang, ok := releaseLanguageTokens[rest]; ok {
				return releaseLanguageToken{tag: lang.tag, subtitle: prefix == "vost"}
			}
		}
	}
	for _, suffix := range []string{"subtitles", "subtitle", "subs", "sub", "audio"} {
		if rest, ok := strings.CutSuffix(token, suffix); ok {
			if lang, ok := releaseLanguageTokens[rest]; ok {
				return releaseLanguageToken{tag: lang.tag, subtitle: suffix != "audio"}
			}
		}
	}
	return releaseLanguageToken{}
}

// isSubtitleWord reports a standalone subtitle marker, as in Eng.Sub.
func isSubtitleWord(lower string) bool {
	switch lower {
	case "sub", "subs", "subtitle", "subtitles":
		return true
	}
	return false
}

// splitMetaGroups splits like strings.FieldsFunc(meta, isMetaSep) and numbers
// each token's tag group. Groups break at brackets, a free-standing dash
// (ENG.-.sub.FR) and runs of spaces, which is where callers leave stripped
// brackets ([JPN][Sub ITA] arrives as "JPN  Sub ITA").
func splitMetaGroups(meta string) (tokens []string, groups []int) {
	group, start, sepStart := 0, -1, 0
	for i, r := range meta {
		if isMetaSep(r) {
			if start >= 0 {
				tokens, groups = append(tokens, meta[start:i]), append(groups, group)
				start, sepStart = -1, i
			}
			continue
		}
		if start < 0 {
			if sep := meta[sepStart:i]; strings.ContainsAny(sep, "[]()") ||
				len(sep) > 1 && (strings.Contains(sep, "-") || strings.Count(sep, " ") > 1) {
				group++
			}
			start = i
		}
	}
	if start >= 0 {
		tokens, groups = append(tokens, meta[start:]), append(groups, group)
	}
	return tokens, groups
}

// markSubtitleWords reports which language tokens a standalone subtitle word
// applies to within its tag group: the following run of languages
// (ENG.-.sub.FR, Sub.Ita.Eng, ITA.ENG.Sub.ITA), otherwise the preceding
// language (Eng.Sub, ENG.FR.Sub).
func markSubtitleWords(tokens []string, groups []int, langs []releaseLanguageToken) []bool {
	subtitle := make([]bool, len(tokens))
	for j, token := range tokens {
		if !isSubtitleWord(strings.ToLower(token)) {
			continue
		}
		k := j + 1
		for ; k < len(tokens) && groups[k] == groups[j] && langs[k].valid(); k++ {
			subtitle[k] = true
		}
		if k == j+1 && j > 0 && groups[j-1] == groups[j] && langs[j-1].valid() {
			subtitle[j-1] = true
		}
	}
	return subtitle
}

// extractLanguages identifies generic multilingual markers and explicit
// language tags from the metadata region. Tags marked as subtitles (VOSTFR,
// SweSub, Eng.Sub) are returned separately from the other language tags.
func extractLanguages(meta string) (languages, subtitles []language.Tag, multilingual bool) {
	meta = normalizeSubtitleAliases(meta)
	seenLanguage := make(map[language.Tag]bool)
	seenSubtitle := make(map[language.Tag]bool)
	distinct := make(map[language.Tag]bool)

	tokens, groups := splitMetaGroups(meta)
	langs := make([]releaseLanguageToken, len(tokens))
	for i, token := range tokens {
		lower := strings.ToLower(token)
		upper := token == strings.ToUpper(token)
		metadataNeighbor := i > 0 && isKnownToken(tokens[i-1]) || i+1 < len(tokens) && isKnownToken(tokens[i+1])
		switch lower {
		case "multi", "multiple", "dual", "dl":
			// DL means dual language, except in the source tag WEB-DL.
			if lower == "dl" && i > 0 && strings.EqualFold(tokens[i-1], "web") {
				continue
			}
			multilingual = multilingual || upper || metadataNeighbor
			continue
		}
		lang := lookupReleaseLanguage(lower)
		// Weak words and short codes can also be episode-title text (It Was
		// the Change, Cinco de Mayo, Greek Life). Require release-tag context.
		if len(lower) == 2 && !upper || lang.fullName && !upper && !metadataNeighbor {
			continue
		}
		langs[i] = lang
	}

	subtitleWord := markSubtitleWords(tokens, groups, langs)
	for i, lang := range langs {
		if !lang.valid() {
			continue
		}
		distinct[lang.tag] = true
		if lang.subtitle || subtitleWord[i] {
			if !seenSubtitle[lang.tag] {
				subtitles = append(subtitles, lang.tag)
				seenSubtitle[lang.tag] = true
			}
			continue
		}
		if !seenLanguage[lang.tag] {
			languages = append(languages, lang.tag)
			seenLanguage[lang.tag] = true
		}
	}

	return languages, subtitles, multilingual || len(distinct) > 1
}
