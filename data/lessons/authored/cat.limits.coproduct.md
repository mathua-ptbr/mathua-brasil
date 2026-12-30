# Coprodutos categóricos

Um coproduto é o dual categórico de um produto: ele vem com inclusões de cada parcela e é caracterizado por uma fatoração única de aplicações a partir da família. Em conjuntos, ele é a união disjunta; em categorias finas, é o supremo; e em grupos, é o produto livre. Esta lição define coprodutos, conta-os e às suas aplicações em conjuntos e categorias finas e prova sua propriedade universal.

## Definição e notação

Seja $\{A_i\}_{i\in I}$ uma família de objetos em uma categoria $\mathcal{C}$. Um **coproduto** é um objeto $C$ junto com morfismos $\iota_i:A_i\to C$ tais que, para todo objeto $Y$ e toda família de morfismos $h_i:A_i\to Y$, existe um único morfismo $h:C\to Y$ satisfazendo $h\circ\iota_i=h_i$ para todo $i$. As aplicações $\iota_i$ são as **inclusões** ou injeções no coproduto.

## Propriedade universal e coprodutos em conjuntos

Na categoria dos conjuntos, o coproduto de uma família de conjuntos é a sua união disjunta, com as inclusões enviando cada conjunto para sua cópia etiquetada. Se há $n$ conjuntos, cada um com cardinalidade $k$, o coproduto tem $nk$ elementos, porque elementos de parcelas diferentes permanecem distintos mesmo quando os próprios conjuntos se sobrepõem como conjuntos abstratos.

## Morfismos a partir de um coproduto

Um morfismo de um coproduto de $n$ conjuntos, cada um com cardinalidade $k$, em um conjunto de $m$ elementos é determinado de forma única por $n$ funções de um conjunto de $k$ elementos no contradomínio. Cada uma dessas funções tem $m^k$ escolhas e as escolhas são independentes, então o número de morfismos é $(m^k)^n=m^{kn}$. Equivalentemente, o coproduto tem $nk$ elementos e há $m^{nk}$ funções dele no contradomínio.

## Coprodutos em categorias finas

Em uma categoria fina, o coproduto de dois objetos é o seu menor limitante superior, ou supremo. Em uma cadeia com $n$ objetos, o supremo é o máximo e o número de pares ordenados de objetos cujo coproduto é o $c$-ésimo objeto é $c^2-(c-1)^2=2c-1$. Em um produto de cadeias de $a$ e $b$ elementos, o supremo é coordenada a coordenada e a contagem para o elemento máximo é $(2a-1)(2b-1)$.

## Teorema e esboço de prova

**Teorema.** Os coprodutos são únicos a menos de isomorfismo único e um morfismo a partir de um coproduto é determinado por suas restrições às inclusões.

- Prova. A prova é o dual da prova para produtos. Se $(C,\iota_i)$ e $(C',\iota'_i)$ são coprodutos, a propriedade universal de $C$ aplicada a $(C',\iota'_i)$ fornece um único $u:C\to C'$ com $u\circ\iota_i=\iota'_i$, e a propriedade de $C'$ aplicada a $(C,\iota_i)$ fornece um único $v:C'\to C$ com $v\circ\iota'_i=\iota_i$. Então $u\circ v$ e $1_{C'}$ satisfazem ambas as mesmas restrições, logo $u\circ v=1_{C'}$ e, de modo análogo, $v\circ u=1_C$. Se $f,g:C\to Y$ têm $f\circ\iota_i=g\circ\iota_i$ para todo $i$, ambas as fatorações do mesmo cone cocone são iguais.

## Exemplo resolvido

Em $\mathbf{Set}$, um coproduto de 4 conjuntos, cada um de tamanho 3, tem $4\cdot3=12$ elementos. O número de funções desse coproduto em um conjunto de 2 elementos é $2^{12}=4096$. Na categoria fina de uma cadeia com 5 objetos, o número de pares ordenados cujo coproduto é o 3º objeto é $2\cdot3-1=5$.

## Contraexemplo e erro comum

Na categoria dos grupos abelianos, o coproduto é a soma direta, que, para dois grupos finitos, é o seu produto direto. Na categoria de todos os grupos, o coproduto é o produto livre, que é infinito para dois grupos finitos não triviais. Assim, o mesmo adjetivo "coproduto" produz construções diferentes em categorias diferentes, e deve-se usar a propriedade universal em vez de uma fórmula conjuntista pressuposta.

### Erro comum

Um erro comum é calcular um coproduto em conjuntos como uma interseção ou como uma união sem etiquetagem quando os conjuntos se sobrepõem. A união de dois conjuntos com interseção não vazia identifica elementos comuns, o que viola a propriedade universal do coproduto, porque as inclusões não distinguiriam as duas cópias. O coproduto é sempre a união disjunta.

## Conceitos relacionados

Esta lição se baseia em produtos e categorias opostas. Ela conduz a pushouts, colimites e preservação de colimites por adjuntos à esquerda.
