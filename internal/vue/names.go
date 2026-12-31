package vue

import "strings"

// Tags of HTML, SVG and MathML, which Vue never replaces with a component.
var native = map[string]bool{"component": true} // <component :is> has no name of its own.

func init() {
	for tag := range strings.FieldsSeq(`
		html body base head link meta style title address article aside footer header hgroup
		h1 h2 h3 h4 h5 h6 nav section search div dd dl dt figcaption figure picture hr img li main
		ol p pre ul a b abbr bdi bdo br cite code data dfn em i kbd mark q rp rt ruby s samp
		small span strong sub sup time u var wbr area audio map track video embed object param
		source canvas script noscript del ins caption col colgroup table thead tbody td th tr
		button datalist fieldset form input label legend meter optgroup option output progress
		select textarea details dialog menu summary template slot blockquote iframe tfoot
		svg animate animateMotion animateTransform circle clipPath color-profile defs desc
		discard ellipse feBlend feColorMatrix feComponentTransfer feComposite feConvolveMatrix
		feDiffuseLighting feDisplacementMap feDistantLight feDropShadow feFlood feFuncA feFuncB
		feFuncG feFuncR feGaussianBlur feImage feMerge feMergeNode feMorphology feOffset
		fePointLight feSpecularLighting feSpotLight feTile feTurbulence filter foreignObject g
		image line linearGradient marker mask metadata mpath path pattern polygon polyline
		radialGradient rect set stop switch symbol text textPath tspan use view
		math annotation annotation-xml maction menclose merror mfenced mfrac mglyph mi mlabeledtr
		mlongdiv mmultiscripts mn mo mover mpadded mphantom mprescripts mroot mrow ms mscarries
		mscarry msgroup msline mspace msqrt msrow mstack mstyle msub msubsup msup mtable mtd
		mtext mtr munder munderover none semantics`) {
		native[tag] = true
	}
}

// IsNative tells the tags that are never a component of the project.
func IsNative(tag string) bool { return native[tag] }

// Names returns the variables that a tag can refer to, in the order that Vue tries them: as
// written, in camelCase and in PascalCase. <Card> never refers to a variable called card.
func Names(tag string) []string {
	first, rest, _ := strings.Cut(tag, "-")
	return []string{tag, first + Pascal(rest), Pascal(tag)}
}
