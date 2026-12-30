# Extensões de Kan

As extensões de Kan generalizam limites, colimites, adjuntos e restrição de escalares ao estender um funtor ao longo de outro funtor. A extensão de Kan à esquerda é definida por uma transformação natural universal e calculada como um colimite sobre uma categoria vírgula; a extensão de Kan à direita é sua dual e calculada como um limite. Esta aula define extensões de Kan, calcula-as ao longo do funtor da categoria discreta para a categoria terminal e conta transformações naturais em exemplos.

## Definição e notação

Sejam $K:\mathcal{C}\to\mathcal{D}$ e $F:\mathcal{C}\to\mathcal{E}$ funtores. Uma **extensão de Kan à esquerda** de $F$ ao longo de $K$ é um funtor $L:\mathcal{D}\to\mathcal{E}$ com uma transformação natural $\eta:F\Rightarrow L\circ K$ universal entre tais pares: para todo $G:\mathcal{D}\to\mathcal{E}$ e transformação natural $\alpha:F\Rightarrow G\circ K$ existe uma única transformação natural $\beta:L\Rightarrow G$ com $\beta_K\circ\eta=\alpha$. A **extensão de Kan à direita** é a noção dual com $\varepsilon:R\circ K\Rightarrow F$.

## Extensão de Kan à esquerda como colimite

Seja $K:D_n\to\mathbf{1}$ o único funtor da categoria discreta sobre $n$ objetos para a categoria terminal e seja $F:D_n\to\mathbf{Set}$ associando um conjunto de $k$ elementos a cada objeto. A extensão de Kan à esquerda de $F$ ao longo de $K$ avaliada no único objeto é o colimite de $F$, que é o coproduto de $n$ cópias de um conjunto de $k$ elementos. Logo, tem $nk$ elementos.

## Extensão de Kan à direita como limite

Com o mesmo $K$ e $F$, a extensão de Kan à direita de $F$ ao longo de $K$ no único objeto é o limite de $F$, ou seja, o produto de $n$ cópias de um conjunto de $k$ elementos. Tem $k^n$ elementos. Para $n=3$ e $k=2$, a extensão de Kan à direita tem $2^3=8$ elementos, enquanto a extensão de Kan à esquerda tem 6 elementos.

## Extensões de Kan e transformações naturais

As extensões de Kan podem ser caracterizadas por isomorfismos naturais de categorias de funtores: $\operatorname{Nat}(LF,G)\cong\operatorname{Nat}(F,G\circ K)$ para extensões de Kan à esquerda. Contar transformações naturais em categorias discretas ilustra a adjunção. Se $F:D_n\to\mathbf{Set}$ associa um conjunto de $k$ elementos a cada objeto e $G$ é constante com valor um conjunto de $m$ elementos, então uma transformação natural $F\Rightarrow G$ é uma função independente de um conjunto de $k$ elementos para um conjunto de $m$ elementos em cada um dos $n$ objetos, dando $(m^k)^n=m^{kn}$ transformações.

## Teorema e esboço de prova

**Proposição.** Extensões de Kan à esquerda ao longo de funtores para a categoria terminal são colimites e extensões de Kan à direita ao longo de tais funtores são limites; ambas são únicas a menos de isomorfismo único.

- Prova. Seja $K:\mathcal{C}\to\mathbf{1}$. Uma extensão de Kan à esquerda de $F:\mathcal{C}\to\mathcal{E}$ ao longo de $K$ é um funtor $L:\mathbf{1}\to\mathcal{E}$, equivalentemente um objeto $L(*)$ de $\mathcal{E}$, juntamente com uma transformação natural $\eta:F\Rightarrow L\circ K$, que é um cocone de $F$ para $L(*)$. A universalidade diz que para todo objeto $E$ e cocone $\alpha:F\Rightarrow E$ existe um único morfismo $L(*)\to E$ compatível com $\eta$ e $\alpha$. Esta é precisamente a propriedade universal de um colimite. A afirmação para a extensão à direita é idêntica com cones e limites. A unicidade das extensões de Kan segue da unicidade dos objetos universais ou diretamente pelo argumento padrão das duas extensões.

## Exemplo resolvido

Seja $D$ discreta sobre 4 objetos e $F:D\to\mathbf{Set}$ associando um conjunto de 3 elementos a cada objeto. A extensão de Kan à esquerda ao longo de $D\to\mathbf{1}$ tem $4\cdot3=12$ elementos no único objeto e a extensão de Kan à direita tem $3^4=81$ elementos. Se $G$ é constante com um conjunto de 2 elementos, o número de transformações naturais $F\Rightarrow G$ é $(2^3)^4=8^4=4096$, que também conta as aplicações de $F$ para $G$ e coincide com a propriedade universal da extensão de Kan à esquerda aplicada a $G$.

## Contraexemplo e erro comum

As extensões de Kan nem sempre existem para funtores arbitrários entre categorias grandes; a existência exige que certos colimites ou limites existam no alvo, como a cocompletude para extensões de Kan à esquerda ao longo de funtores pequenos. Mesmo em categorias completas, a fórmula pontual envolve categorias vírgula e pode produzir objetos grandes se a categoria índice for grande, de modo que é preciso cuidado com questões de teoria dos conjuntos.

### Erro comum

Um erro comum é confundir a extensão de Kan à esquerda com a restrição ao longo de $K$. A restrição envia um funtor sobre $\mathcal{D}$ para sua composição com $K$, indo na direção oposta à da extensão. A extensão de Kan é adjunta à esquerda ou à direita da restrição, não a mesma operação; manter a direção da transformação natural na propriedade universal distingue a extensão à esquerda da à direita.

## Conceitos relacionados

Esta aula se baseia em adjunções, limites e colimites. Ela conduz aos teoremas de densidade, funtores derivados, feixificação e à construção de categorias livres e mônadas.
