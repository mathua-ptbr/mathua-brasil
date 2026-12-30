# Categorias de funtores

Dadas as categorias $\mathcal{C}$ e $\mathcal{D}$, a categoria de funtores $[\mathcal{C},\mathcal{D}]$ tem funtores como objetos e transformações naturais como morfismos. Ela empacota todos os funtores e todas as comparações coerentes entre eles em uma única categoria. Esta lição define a categoria de funtores, conta seus objetos e morfismos em categorias discretas e finas e estuda seus isomorfismos.

## Definição e notação

Para categorias $\mathcal{C}$ e $\mathcal{D}$, a **categoria de funtores** $[\mathcal{C},\mathcal{D}]$ tem como objetos todos os funtores $F:\mathcal{C}\to\mathcal{D}$. Um morfismo de $F$ para $G$ é uma transformação natural $\alpha:F\Rightarrow G$, com composição dada pela composição vertical de transformações naturais e morfismos identidade dados por transformações naturais identidade. Quando $\mathcal{D}=\mathbf{Set}$, a categoria de funtores $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ é a categoria de pré-feixes sobre $\mathcal{C}$.

## Objetos de uma categoria de funtores

Os objetos de $[\mathcal{C},\mathcal{D}]$ são funtores. Se ambas as categorias são discretas com $n$ e $m$ objetos, um funtor é uma atribuição arbitrária de um dos $m$ objetos-alvo a cada um dos $n$ objetos-fonte, de modo que a categoria de funtores tem $m^n$ objetos. Não há restrições não triviais sobre morfismos porque a fonte tem apenas identidades.

## Transformações naturais como morfismos

Os morfismos em uma categoria de funtores são transformações naturais. Seja $D$ a categoria discreta sobre $n$ objetos e $C$ a categoria fina de uma cadeia com $m$ elementos. Um morfismo $F\to G$ em $[D,C]$ é uma transformação natural, que escolhe para cada um dos $n$ objetos um par de valores $f\le g$ na cadeia. Há $m(m+1)/2$ tais pares por objeto e as escolhas são independentes, de modo que a categoria de funtores tem $(m(m+1)/2)^n$ morfismos no total.

## Isomorfismos em uma categoria de funtores

Os isomorfismos em $[D,C]$ são isomorfismos naturais. Como $C$ é uma categoria fina, seus únicos isomorfismos são identidades, então um isomorfismo natural $F\to G$ força $F=G$ e é a transformação identidade. Todo objeto tem exatamente um automorfismo e não há isomorfismos entre objetos distintos. Como há $m^n$ objetos, a categoria de funtores tem exatamente $m^n$ isomorfismos no total.

## Teorema e esboço de prova

**Proposição.** A categoria de funtores $[\mathcal{C},\mathcal{D}]$ é uma categoria e seus isomorfismos são precisamente os isomorfismos naturais.

- Prova. A composição de transformações naturais é associativa e tem componentes identidade $1_{F(x)}$, de modo que os axiomas de categoria valem. Se uma transformação natural $\alpha:F\Rightarrow G$ é um isomorfismo em $[\mathcal{C},\mathcal{D}]$, ela tem um inverso natural $\beta$ e avaliar em cada objeto mostra que toda componente $\alpha_x$ é um isomorfismo. Reciprocamente, se toda componente é um isomorfismo, os inversos componente a componente se organizam em uma transformação natural pelo mesmo cálculo do teorema sobre isomorfismos naturais, de modo que $\alpha$ é invertível na categoria de funtores.

## Exemplo resolvido

Para $D$ discreta sobre 3 objetos e $E$ discreta sobre 4 objetos, a categoria de funtores $[D,E]$ tem $4^3=64$ objetos e apenas morfismos identidade. Para $D$ discreta sobre 2 objetos e $C$ uma cadeia de 3 elementos, $[D,C]$ tem $3^2=9$ objetos e $(3\cdot4/2)^2=6^2=36$ morfismos no total, dos quais 9 são identidades e 9 são isomorfismos.

## Contraexemplo e erro comum

A categoria de funtores $[\mathbf{Set},\mathbf{Set}]$ não é fina e os morfismos em uma categoria de funtores não são famílias arbitrárias. Seja $F=G$ o funtor identidade em $\mathbf{Set}$ e defina $\alpha_X:X\to X$ como a identidade para todo conjunto $X$, exceto $X=\{0,1\}$, onde $\alpha_X$ troca 0 e 1. Tome a função $f:\{*\}\to\{0,1\}$ com $f(*)=0$. A naturalidade exigiria $\alpha_{\{0,1\}}(f(*))=f(\alpha_{\{*\}}(*))$, o que diz $1=0$, uma contradição. Portanto, essa família de componentes não é uma transformação natural.

### Erro comum

Um erro comum é tratar os morfismos em uma categoria de funtores como famílias arbitrárias de morfismos no alvo. Uma família $(\alpha_x)$ é um morfismo somente se todo quadrado de naturalidade comuta. Em uma categoria-fonte discreta, a condição de naturalidade acaba sendo vazia, o que pode ocultar esse requisito em exemplos simples.

## Conceitos relacionados

Esta lição se baseia em transformações naturais e categorias de funtores. Ela leva ao mergulho de Yoneda, às categorias de pré-feixes, às equivalências de categorias e à definição de funtores adjuntos por meio de isomorfismos naturais de hom-funtores.
