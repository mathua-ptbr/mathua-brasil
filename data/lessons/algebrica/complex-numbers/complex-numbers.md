# Números Complexos


## Introdução

Os números complexos surgem para superar as limitações do conjunto dos números reais \(\mathbb{R}\), particularmente a impossibilidade de extrair raízes de índice par de números negativos. Uma consequência importante dessa restrição é a incapacidade de determinar as soluções de uma equação do 2º grau com discriminante negativo.

No conjunto dos números reais \( \mathbb{R} \), é impossível encontrar um número cujo quadrado seja \(-1\), pois o quadrado de qualquer número real é sempre não negativo. Consequentemente, resolver a equação \( p(x) = x^2 + 1 = 0 \) não tem soluções em \( \mathbb{R} \). De fato, isso levaria a \( x^2 = -1 \), o que nunca é satisfeito no conjunto dos números reais \( \mathbb{R} \).

A partir dessa mesma equação, introduzimos o símbolo \( i \), conhecido como unidade imaginária, que é definido pela propriedade:
\[ i^2 = -1 \]

Dessa forma, a equação \( x^2 + 1 = 0 \) tem duas raízes complexas distintas, dadas por \( \pm i \).

## Construção dos números complexos

A introdução dos números complexos às vezes é tratada como uma questão de notação conveniente, como se o símbolo \( i \) fosse simplesmente declarado satisfazer \( i^2 = -1 \) e o assunto estivesse encerrado. Essa abordagem deixa uma questão importante sem resposta: tal objeto realmente existe e, se sim, em que sentido matemático? A resposta exige uma breve incursão na construção de \( \mathbb{C} \) a partir dos números reais.

O ponto de partida é o produto cartesiano \( \mathbb{R}^2 \), o conjunto de todos os pares ordenados de números reais. Cada elemento desse conjunto é um par da forma \( (a, b) \) com \( a, b \in \mathbb{R} \). Esse conjunto é o familiar plano euclidiano, mas aqui queremos dotá-lo de uma estrutura algébrica que o torne um corpo. Para isso, a adição e a multiplicação devem ser definidas em \( \mathbb{R}^2 \).

A adição é definida componente a componente. Dados dois pares \( (a, b) \) e \( (c, d) \), sua soma é a seguinte:
\[
(a,\\, b) + (c,\\, d) \\;=\\; (a + c,\\; b + d)
\]
Esta é a extensão natural da adição de vetores no plano e não apresenta dificuldade.


A multiplicação é mais sutil, e é precisamente aqui que a estrutura algébrica dos números complexos diverge daquela de \( \mathbb{R}^2 \) visto apenas como espaço vetorial. O produto de dois pares é definido como segue.
\[
(a,\\, b) \cdot (c,\\, d) \\;=\\; (ac - bd,\\; ad + bc)
\]
Essa regra não é arbitrária. É a única multiplicação que transforma \( \mathbb{R}^2 \) em um corpo que estende \( \mathbb{R} \), como ficará evidente assim que a conexão com a notação algébrica padrão for explicitada. O conjunto \( \mathbb{R}^2 \) dotado dessas duas operações é denotado \( \mathbb{C} \) e seus elementos são chamados de números complexos.

Os números reais se imergem em \( \mathbb{C} \) por meio da identificação \( a \mapsto (a, 0) \). Pode-se verificar diretamente que essa aplicação preserva tanto a adição quanto a multiplicação, de modo que \( \mathbb{R} \) se situa dentro de \( \mathbb{C} \) como um subcorpo em um sentido algébrico preciso. O elemento \( (0, 1) \), que não tem contraparte nessa cópia imersa de \( \mathbb{R} \), desempenha um papel distinto. Calcular seu quadrado de acordo com a regra de multiplicação dá o seguinte resultado.
\[
(0,\\, 1) \cdot (0,\\, 1) \\;=\\; (0 \cdot 0 - 1 \cdot 1,\\; 0 \cdot 1 + 1 \cdot 0) \\;=\\; (-1,\\; 0)
\]
Sob a identificação acima, o par \( (-1, 0) \) corresponde ao número real \( -1 \). Em outras palavras, o elemento \( (0, 1) \) de \( \mathbb{C} \) satisfaz exatamente a relação que o símbolo \( i \) tradicionalmente deve satisfazer. Esse elemento é chamado de unidade imaginária e é denotado \( i \), de modo que, por definição, \( i = (0, 1) \) e, consequentemente, \( i^2 = -1 \). A propriedade \( i^2 = -1 \) não é, portanto, um postulado imposto a um símbolo indefinido: é um teorema que decorre da regra de multiplicação em \( \mathbb{R}^2 \).

Com essa notação estabelecida, todo número complexo \( (a, b) \) pode ser decomposto como uma combinação dos dois elementos da base \( (1, 0) \) e \( (0, 1) \), que correspondem a 1 e \( i \), respectivamente. A decomposição assume a forma familiar \( a + bi \), pois a seguinte cadeia de igualdades é válida.
\[
\begin{align}
(a,\\, b) &= (a,\\, 0) + (0,\\, b) \\\\[6pt]
&= a\cdot(1,\\, 0) + b\cdot(0,\\, 1) \\\\[6pt]
&= a + bi
\end{align}
\]
A notação \( z = a + bi \) é, portanto, uma codificação compacta do par ordenado \( (a, b) \), com \( a \) chamado de parte real e \( b \) de parte imaginária de \( z \). Escreve-se \( \mathrm{Re}(z) = a \) e \( \mathrm{Im}(z) = b \). Observe que a parte imaginária é o número real \( b \), não a quantidade \( bi \).


Resta verificar que as propriedades algébricas esperadas de um corpo realmente valem. A verificação é mecânica, mas vale resumir. Sob a adição, \( \mathbb{C} \) forma um grupo abeliano: a comutatividade e a associatividade são herdadas diretamente de \( \mathbb{R} \), o elemento neutro aditivo é \( (0, 0) \) e o inverso aditivo de \( (a, b) \) é \( (-a, -b) \).

A multiplicação também é comutativa e associativa, como se pode confirmar por cálculo direto, e o elemento neutro multiplicativo é \( (1, 0) \). A propriedade distributiva é válida. A única propriedade que exige atenção genuína é a existência de inversos multiplicativos para elementos não nulos. Dado \( (a, b) \neq (0, 0) \), verifica-se que seu inverso multiplicativo é o seguinte par.
\[
(a,\\, b)^{-1} \\;=\\; \left(\frac{a}{a^2 + b^2},\\; \frac{-b}{a^2 + b^2}\right)
\]
O denominador \( a^2 + b^2 \) é estritamente positivo quando \( (a, b) \neq (0, 0) \), o que garante que a fórmula está bem definida para todo número complexo não nulo. A conclusão é que \( \mathbb{C} \), conforme construído, é um corpo. Além disso, como \( \mathbb{R} \) se imerge nele como um subcorpo, \( \mathbb{C} \) é um corpo de extensão de \( \mathbb{R} \). Este é o sentido matemático preciso no qual os números complexos estendem o sistema dos números reais.

Pode-se também observar que, como espaço vetorial sobre \( \mathbb{R} \), o corpo \( \mathbb{C} \) tem dimensão dois, com base \( \{1, i\} \). É essa bidimensionalidade que torna tão natural a interpretação geométrica no plano complexo: as partes real e imaginária de um número complexo servem como coordenadas em relação a essa base.

A construção que acabamos de descrever também se generaliza: substituir \( \mathbb{R} \) por um corpo arbitrário \( F \) e buscar uma extensão na qual um polinômio irredutível escolhido tenha uma raiz leva à teoria mais ampla das extensões de corpos, da qual \( \mathbb{C} \cong \mathbb{R}[x]/(x^2 + 1) \) é o exemplo mais simples e mais importante.

## Definição

Um número complexo \( z \) é um número da forma \( z = a + bi \), onde \( a \) e \( b \) são números reais. O conjunto dos números complexos é denotado por \( \mathbb{C} \) e é formalmente definido como segue.
\[
\mathbb{C} := \{ z = a + ib \mid a, b \in \mathbb{R}\}
\]
Seja \( z \) um número complexo qualquer. A quantidade \( a \) é chamada de parte real de \( z \) e é denotada por \( \mathrm{Re}(z) \), enquanto \( b \) é chamada de parte imaginária de \( z \) e é denotada por \( \mathrm{Im}(z) \):
\[
z = a + ib \quad \rightarrow \quad
\begin{cases}
\mathrm{Re}(z) = a \\\\[0.6em]
\mathrm{Im}(z) = b \\\\
\end{cases}
\]
+ A representação \( z = a + ib \) é chamada de forma algébrica de um número complexo. Como estabelecido na construção acima, o número complexo \( a + bi \) é o par ordenado \( (a, b) \in \mathbb{R} \times \mathbb{R} \), e o conjunto \( \mathbb{C} \) coincide com o produto cartesiano \( \mathbb{R} \times \mathbb{R} \) dotado das operações ali definidas.
+ O número complexo \( z = 2 + 3i \) tem parte real 2 e parte imaginária 3.
+ Números da forma \( z = ib \) são chamados de números imaginários puros.


Embora a forma algébrica seja a representação mais familiar dos números complexos, uma maneira alternativa e frequentemente mais poderosa de expressá-los é por meio de sua forma trigonométrica polar:
\[z = r (\cos\theta + i\sin\theta) \]
Outra representação é a forma exponencial:
\[z = r e^{i\theta} \]

## Plano complexo

Devido à estrutura do conjunto \( \mathbb{C} \) como produto cartesiano, os números complexos podem ser representados geometricamente no plano complexo (também conhecido como plano de Gauss ou de Argand), onde a parte real corresponde à coordenada \( x \) e a parte imaginária corresponde à coordenada \( y \). Assim, o número complexo:

\[ z = x + iy \]

pode ser representado como o ponto \( (x, y) \) no plano, que é conhecido como plano de Gauss (ou plano complexo).

![Plano complexo](svg/complex-plane.svg)

Um número imaginário puro é representado pelo par ordenado \( i = (0,1) \).

## Conjugado e módulo

Dado o número complexo \( z = a + bi \), o conjugado de \( z \) é definido como o número complexo:

\[ \overline{z} = a - bi \]

\( \overline{z} \) é representado no plano complexo pelo ponto simétrico a \( z \) em relação ao eixo \( x \).

Dado o número complexo \( z = a + bi \), o módulo de \( z \) é definido como:

\[
|z| = \sqrt{a^2 + b^2}
\]

Ele representa a distância da origem ao ponto \( (a, b) \) no plano complexo. Essa definição é derivada diretamente do teorema de Pitágoras, pois o módulo corresponde à hipotenusa de um triângulo retângulo com catetos de comprimentos \( |a| \) e \( |b| \):

\[
|z|^2 = a^2 + b^2
\]

## Exemplo

Consideremos o número complexo \(z = 3 + 2i\). Usando a fórmula do módulo, substituímos \( a = 3 \) e \( b = 2 \):

\[|z| = \sqrt{3^2 + 2^2} = \sqrt{9 + 4} = \sqrt{13}\]

Assim, o módulo de \( z = 3 + 2i \) é:

\[|z| = \sqrt{13} \approx 3,61 \]

> Esse valor representa a distância de \( z \) à origem no plano complexo para o número complexo \(3 + 2i\).

## Argumento

O argumento de um número complexo \( z = a + bi \) é o ângulo \( \theta \) formado entre o semieixo real positivo e o segmento que liga a origem ao ponto \( (a, b) \) no plano complexo. Ele é medido em radianos, no sentido anti-horário a partir do semieixo real positivo, e é denotado por \( \arg(z) \).

O argumento não é determinado de forma única: dois ângulos quaisquer que difiram por um múltiplo inteiro de \( 2\pi \) descrevem a mesma direção geométrica. Para resolver essa ambiguidade, costuma-se trabalhar com o argumento principal, denotado \( \mathrm{Arg}(z) \), que é o único valor de \( \theta \) que satisfaz a seguinte condição.
\[
-\pi < \mathrm{Arg}(z) \leq \pi
\]

Calcular o argumento exige cuidado, pois a fórmula ingênua \( \theta = \arctan(b/a) \) é insuficiente: a função arco-tangente retorna valores apenas no intervalo \( (-\pi/2,\, \pi/2) \), que cobre somente a metade direita do plano complexo e falha completamente quando \( a = 0 \). A determinação correta de \( \theta \) depende do quadrante em que \( (a, b) \) se encontra e deve ser tratada caso a caso.

Quando \( a > 0 \), o ponto está no semiplano direito e o argumento principal é dado pela arco-tangente.
\[
\mathrm{Arg}(z) = \arctan\\!\left(\frac{b}{a}\right)
\]
Quando \( a < 0 \) e \( b \geq 0 \), o ponto está no segundo quadrante, e uma correção de \( \pi \) deve ser adicionada para trazer o ângulo à faixa correta.
\[
\mathrm{Arg}(z) = \arctan\\!\left(\frac{b}{a}\right) + \pi
\]
Quando \( a < 0 \) e \( b < 0 \), o ponto está no terceiro quadrante, e a correção é \( -\pi \).
\[
\mathrm{Arg}(z) = \arctan\\!\left(\frac{b}{a}\right) - \pi
\]
Quando \( a = 0 \), o ponto está sobre o eixo imaginário e a arco-tangente é indefinida. Nesse caso, o argumento é determinado diretamente pelo sinal de \( b \): se \( b > 0 \), então \( \mathrm{Arg}(z) = \pi/2 \), e se \( b < 0 \), então \( \mathrm{Arg}(z) = -\pi/2 \). O caso \( z = 0 \) é excluído, pois o argumento da origem é indefinido.


Como ilustração, considere o número complexo \( z = -1 + i \). Sua parte real é negativa e sua parte imaginária é positiva, então o ponto está no segundo quadrante. Aplicar a arco-tangente à razão \( b/a = 1/(-1) = -1 \) dá \( \arctan(-1) = -\pi/4 \), que cai no quarto quadrante e é, portanto, incorreto. Como \( a < 0 \) e \( b \geq 0 \), a correção de \( +\pi \) deve ser aplicada, resultando no seguinte.
\[
\mathrm{Arg}(z) = -\frac{\pi}{4} + \pi = \frac{3\pi}{4}
\]
Esse valor é consistente com a posição geométrica de \( z = -1 + i \): o ponto está a distâncias iguais de ambos os eixos no segundo quadrante, formando um ângulo de \( 135° \) com o semieixo real positivo.

## Propriedades de \(\mathbb{C}\)

A soma e o produto de números complexos satisfazem as propriedades associativa, comutativa e distributiva, assim como o conjunto dos números reais.
Propriedade associativa para a soma e o produto. Ao somar ou multiplicar números complexos, a maneira como os números são agrupados não afeta o resultado.
\[(z_1 + z_2) + z_3 = z_1 + (z_2 + z_3) \]
\[(z_1 \cdot z_2) \cdot z_3 = z_1 \cdot (z_2 \cdot z_3) \]
Propriedade comutativa. A ordem em que dois números complexos são somados ou multiplicados não altera o resultado.
\[z_1 + z_2 = z_2 + z_1 \]
\[z_1 \cdot z_2 = z_2 \cdot z_1 \]
Propriedade distributiva. Multiplicar um número por uma soma dá o mesmo resultado que multiplicar cada parcela individualmente e depois somar os produtos.
\[z_1 \cdot (z_2 + z_3) = z_1 \cdot z_2 + z_1 \cdot z_3 \]
O número complexo \( 0 + 0i \) é o elemento neutro aditivo em \( \mathbb{C} \), pois para todo número complexo \( z = a + bi \), temos:
\[
\begin{align}
z + (0 + 0i) &= (a + bi) + (0 + 0i) \\\\[6pt]
&= (a + 0) + (b + 0)i \\\\[6pt]
&= a + bi \\\\[6pt]
&= z
\end{align}
\]
O número complexo \( 1 + 0i \) é o elemento neutro multiplicativo em \( \mathbb{C} \), pois para todo número complexo \( z = a + bi \), temos:
\[
\begin{align}
z \cdot (1 + 0i) &= (a + bi) \cdot (1 + 0i) \\\\[6pt]
&= a \cdot 1 + a \cdot 0i + bi \cdot 1 + bi \cdot 0i \\\\[6pt]
&= a + bi \\\\[6pt]
&= z
\end{align}
\]
O oposto de \( a + bi \) é o número complexo:
\[-(a + bi) = -a - bi \]
O inverso de um número complexo não nulo \( z = a + bi \) é o número complexo:
\[\frac{1}{z} = \frac{a}{a^2 + b^2} - \frac{b}{a^2 + b^2} i \]
Números complexos da forma \( z = a + 0i \), em que a parte imaginária é zero, são precisamente os números reais.
O conjunto dos números complexos \( \mathbb{C} \) não pode ser ordenado de maneira compatível com a adição e a multiplicação. Se existisse uma ordem total \( \leq \) em \( \mathbb{C} \), deveríamos poder comparar \( i \) com 0. Há dois casos possíveis:
+ Se \( i > 0 \), então multiplicando ambos os lados por \( i \) obtemos \( i^2 = -1 > 0 \), o que é uma contradição.
+ Se \( i < 0 \), multiplicando ambos os lados por \( i \) novamente chegamos à mesma contradição: \( -1 > 0 \).
Como nenhum dos casos é válido, nenhuma ordem total em \( \mathbb{C} \) pode ser definida.
