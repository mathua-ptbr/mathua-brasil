## Introdução

Seja $f \colon A \to B$ uma função com domínio $A$ e contradomínio $B.$ Para um $y \in B$ fixado, o conjunto dos argumentos que a função envia em $y$ é a fibra de $f$ sobre $y:$

$$
f^{-1}(\{\ y\ \}) = \{\ x \in A \mid f(x) = y \ \}
$$

A notação $f^{-1}(\{\ y\ \})$ denota a pré-imagem do conjunto unitário $\{\ y\ \}$ e não pressupõe que $f$ tenha função inversa.

Os elementos desse conjunto são as soluções da equação $f(x) = y$ na incógnita $x.$ A injetividade, a sobrejetividade e a bijetividade descrevem o número de soluções dessa equação à medida que $y$ percorre o contradomínio.

> Uma função associa exatamente um valor $y = f(x)$ a cada $x \in A.$ Aqui $x$ é fixado e $y$ é a incógnita. As três propriedades, em vez disso, fixam $y$ e contam suas pré-imagens em $A.$ Uma função que falha em uma delas ainda é uma função.

## Definições

A função $f$ é injetora quando a equação $f(x) = y$ tem no máximo uma solução para todo $y \in B,$ de modo que nenhuma fibra contém dois elementos distintos. A mesma condição pode ser escrita em termos de dois argumentos:

$$
\forall x_1, x_2 \in A, \quad f(x_1) = f(x_2) \ \Rightarrow \ x_1 = x_2
$$

A forma contrapositiva da mesma implicação diz que argumentos distintos têm imagens distintas:

$$
\forall x_1, x_2 \in A, \quad x_1 \neq x_2 \ \Rightarrow \ f(x_1) \neq f(x_2)
$$

![](/diagrams/algebrica/injective-surjective-and-bijective-functions-1.svg)

Uma função injetora é uma injeção. O valor $f(x)$ determina o argumento $x,$ de modo que uma injeção pode ser invertida no conjunto dos valores que ela atinge.

- - -

A função $f$ é sobrejetora quando a equação $f(x) = y$ tem pelo menos uma solução para todo $y \in B,$ de modo que nenhuma fibra é vazia:

$$
\forall y \in B, \ \exists x \in A \ \text{ tal que } \ f(x) = y
$$

A imagem de $f$ é o conjunto $f(A)$ dos valores atingidos. Como $f(A) \subseteq B$ para toda função, $f$ é sobrejetora exatamente quando a inclusão reversa $B \subseteq f(A)$ também vale. Equivalentemente:

$$
f(A) = B
$$

![](/diagrams/algebrica/injective-surjective-and-bijective-functions-2.svg)

Uma função sobrejetora é uma sobrejeção. A propriedade depende do contradomínio declarado. Substituir $B$ por $f(A)$ produz uma função sobrejetora com os mesmos valores.

- - -

A função $f$ é bijetora quando a equação $f(x) = y$ tem exatamente uma solução para todo $y \in B,$ de modo que toda fibra consiste em um único elemento:

$$
\forall y \in B, \ \exists! x \in A \ \text{ tal que } \ f(x) = y
$$

O símbolo $\exists!$ abrevia a expressão "existe exatamente um". A existência para todo $y$ é a sobrejetividade, enquanto a unicidade é a injetividade. Assim, uma função é bijetora exatamente quando é injetora e sobrejetora.

![](/diagrams/algebrica/injective-surjective-and-bijective-functions-3.svg)

Uma função bijetora é uma bijeção. Cada elemento de $A$ tem uma imagem em $B,$ e cada elemento de $B$ é a imagem de exatamente um elemento de $A.$

- - -

Uma função pode falhar em qualquer uma das condições ou em ambas.

![](/diagrams/algebrica/injective-surjective-and-bijective-functions-4.svg)

Para provar que qualquer uma das propriedades falha, apresente um contraexemplo explícito. Para mostrar que $f$ não é injetora, exiba dois argumentos $x_1 \neq x_2$ com $f(x_1) = f(x_2).$ Para mostrar que $f$ não é sobrejetora, exiba um elemento $y \in B$ e prove que $f(x) = y$ não tem solução.

Considere a função $f \colon \mathbb{Z} \to \mathbb{Z}$ definida nos inteiros por:

$$
f(n) = n(n - 1)
$$

Como $0 \neq 1$ mas $f(0) = f(1),$ a função $f$ não é injetora. Um dos dois inteiros consecutivos $n$ e $n - 1$ é par, então $f(n)$ é par para todo $n.$ O inteiro ímpar 1, portanto, tem fibra vazia, e $f$ não é sobrejetora.

## Quatro funções nos inteiros

As quatro combinações das duas propriedades ocorrem entre funções de $\mathbb{Z}$ em $\mathbb{Z}.$ Considere a translação $t,$ a função de dobramento $d,$ a função de metade $h$ definida usando a função piso, e a função de quadrado $q:$

$$
t(n) = n + 3, \quad d(n) = 2n, \quad h(n) = \left\lfloor \frac{n}{2} \right\rfloor, \quad q(n) = n^2
$$

A translação é bijetora porque $n \mapsto n - 3$ é sua inversa. A função de dobramento é injetora, pois $2n = 2m$ implica $n = m,$ e não é sobrejetora, pois um inteiro ímpar nunca é o dobro de um inteiro. A função de metade é sobrejetora, porque $h(2k) = k$ para todo $k \in \mathbb{Z},$ e não é injetora, porque $h(0) = h(1) = 0.$ A função de quadrado não é injetora nem sobrejetora, pois $q(-1) = q(1)$ e nenhum inteiro tem quadrado $-1.$

| Função em $\mathbb{Z}$ | Injetora | Sobrejetora |
|---|---|---|
| $t(n) = n + 3$ | sim | sim |
| $d(n) = 2n$ | sim | não |
| $h(n) = \lfloor n/2 \rfloor$ | não | sim |
| $q(n) = n^2$ | não | não |

Se o contradomínio de cada função for substituído por sua imagem, toda função se torna sobrejetora e sua injetividade permanece inalterada.

## Leitura das duas condições no gráfico

Para uma função $f \colon A \to B$ com $A, B \subseteq \mathbb{R},$ ambas as condições podem ser lidas no gráfico:

$$
G_f = \{\ (x, f(x)) \mid x \in A \ \}
$$

Fixe uma altura $c \in B$ e intersecte $G_f$ com a reta horizontal $y = c.$ Um ponto da interseção tem a forma $(x, c)$ com $f(x) = c,$ então os pontos de interseção correspondem aos elementos da fibra sobre $c.$ Assim, o número de pontos de interseção é igual ao tamanho da fibra:

+ A função é injetora quando toda reta horizontal de altura $c \in B$ encontra o gráfico no máximo uma vez.
+ A função é sobrejetora quando toda reta desse tipo encontra o gráfico pelo menos uma vez.
+ A função é bijetora quando toda reta desse tipo encontra o gráfico exatamente uma vez.

Esse critério é o teste da reta horizontal. Ele difere do teste da reta vertical, que decide se uma curva no plano é ou não o gráfico de uma função, conforme descrito no verbete sobre funções. Alturas fora do contradomínio não impõem condição alguma, então o teste deve ser aplicado apenas às retas $y = c$ com $c \in B.$

- - -

O gráfico de uma função estritamente crescente encontra cada reta horizontal no máximo uma vez.

![](/diagrams/algebrica/injective-surjective-and-bijective-functions-5.svg)

Se uma reta horizontal encontrasse o gráfico em dois pontos $(x_1, c)$ e $(x_2, c)$ com $x_1 < x_2,$ o crescimento estrito daria $f(x_1) < f(x_2),$ uma contradição. Assim, toda fibra tem no máximo um elemento e $f$ é injetora. A injetividade exige essa conclusão para todo $c \in B,$ e não apenas para a altura mostrada.

- - -

Uma única reta horizontal que encontra o gráfico mais de uma vez prova que a função não é injetora.

![](/diagrams/algebrica/injective-surjective-and-bijective-functions-6.svg)

A reta $y = c$ cruza este gráfico em três pontos, então a equação $g(x) = c$ tem três soluções e a fibra sobre $c$ tem três elementos. Logo, $g$ não é injetora. Toda reta horizontal encontra o gráfico, então $g$ é sobrejetora.

- - -

Três funções de $\mathbb{R}$ em $\mathbb{R}$ mostram como o gráfico e o contradomínio determinam as duas propriedades. A função exponencial $x \mapsto e^x$ é estritamente crescente, logo injetora. Seus valores são positivos, então a equação $e^x = -1$ não tem solução e a função não é sobrejetora em $\mathbb{R}.$

A função polinomial cúbica $x \mapsto x^3 - x$ assume valores positivos e negativos arbitrariamente grandes. Ela é contínua, então o teorema do valor intermediário garante uma solução de $x^3 - x = y$ para todo $y$ real, e a função é sobrejetora. Ela não é injetora, porque $x^3 - x$ se anula em $-1,$ em 0 e em 1.

A terceira função usa o valor absoluto:

$$
g(x) = \frac{x}{1 + |x|}
$$

Seus valores satisfazem $|g(x)| < 1,$ então $g$ não é sobrejetora em $\mathbb{R}.$ A função é estritamente crescente em cada uma das duas semirretas. Se $x < 0 \leq z,$ então $g(x) < 0 \leq g(z),$ logo $g$ é estritamente crescente em $\mathbb{R}$ e é injetora. Ela é contínua, e seus limites em $-\infty$ e $+\infty$ são $-1$ e 1, respectivamente. Sua imagem é, portanto, o intervalo $(-1, 1),$ e a mesma fórmula com esse contradomínio define uma bijeção.

Para $0 \leq y < 1,$ a pré-imagem única $x$ satisfaz $x \geq 0,$ e a equação $y = x/(1 + x)$ dá $x = y/(1 - y).$ Para $-1 < y < 0,$ a pré-imagem única $x$ satisfaz $x < 0,$ e a equação $y = x/(1 - x)$ dá $x = y/(1 + y).$ Assim, para todo $y \in (-1, 1),$ a inversa é:

$$
g^{-1}(y) = \frac{y}{1 - |y|}
$$

## O domínio e o contradomínio fazem parte dos dados

Duas funções são iguais quando têm o mesmo domínio, o mesmo contradomínio e os mesmos valores. Alterar qualquer um dos conjuntos altera a função e pode alterar sua injetividade, sobrejetividade ou bijetividade. Duas versões da função exponencial diferem apenas no contradomínio:

$$
\exp \colon \mathbb{R} \to \mathbb{R} \quad \text{e} \quad \exp \colon \mathbb{R} \to (0, +\infty)
$$

A primeira função é injetora mas não sobrejetora. A segunda tem a mesma fórmula e o mesmo domínio, mas é bijetora; sua inversa é o logaritmo natural.

Para qualquer função, substituir $B$ pela imagem $f(A)$ deixa os valores inalterados. A função resultante é a correstrição:

$$
\tilde{f} \colon A \to f(A), \quad \tilde{f}(x) = f(x)
$$

Pela definição de imagem, todo elemento de $f(A)$ é atingido, então $\tilde{f}$ é sobrejetora. Seja $\iota \colon f(A) \to B$ a inclusão. Essa função é injetora, e a função original se fatora como:

$$
f = \iota \circ \tilde{f}
$$

Assim, toda função se fatora como a composição de uma sobrejeção e uma injeção. Alterar o contradomínio afeta as duas propriedades de maneiras diferentes. Ampliar $B$ deixa a injetividade inalterada e pode destruir a sobrejetividade, enquanto reduzir $B$ à imagem restaura a sobrejetividade.

- - -

Restringir o domínio pode restaurar a injetividade. Se $E \subseteq A$ e $f$ é injetora em $E,$ a restrição $f|_E$ com contradomínio $f(E)$ é uma bijeção. A função cosseno não é injetora em $\mathbb{R},$ pois $\cos(-x) = \cos x,$ mas sua restrição a $[0, \pi]$ é estritamente decrescente e atinge todo valor de $[-1, 1].$ Essa restrição é:

$$
\cos|_{[0, \pi]} \colon [0, \pi] \to [-1, 1]
$$

Ela é bijetora, e sua inversa é a função arco cosseno.

## Inversas à esquerda, inversas à direita e invertibilidade

Cada uma das três propriedades corresponde à existência de uma função na direção oposta. Ao longo desta seção, seja $f \colon A \to B,$ e seja $\mathrm{id}_A$ a função identidade em $A.$

Suponha que $A$ seja não vazio. A função $f$ é injetora se e somente se tem uma inversa à esquerda, isto é, uma função $g \colon B \to A$ que satisfaz $g \circ f = \mathrm{id}_A.$ Se tal $g$ existe e $f(x_1) = f(x_2),$ aplicando $g$ obtemos $x_1 = g(f(x_1)) = g(f(x_2)) = x_2.$ Reciprocamente, suponha que $f$ seja injetora e fixe $a_0 \in A.$ Cada $y \in f(A)$ tem exatamente uma pré-imagem, então definir $g(y)$ igual a essa pré-imagem para $y \in f(A)$ e $g(y) = a_0$ para os $y$ restantes define uma função com $g(f(x)) = x.$

Assumindo o axioma da escolha, a função $f$ é sobrejetora se e somente se tem uma inversa à direita, isto é, uma função $g \colon B \to A$ que satisfaz $f \circ g = \mathrm{id}_B.$ Se tal $g$ existe, então $y = f(g(y)),$ logo $g(y)$ é uma pré-imagem de cada $y \in B.$ Reciprocamente, toda fibra de uma função sobrejetora é não vazia, e escolher um elemento $g(y)$ em cada fibra dá $f(g(y)) = y.$

> Uma sobrejeção particular pode ter uma inversa à direita definida por uma regra explícita. A afirmação de que toda sobrejeção tem uma inversa à direita é equivalente ao axioma da escolha. A construção de uma inversa à esquerda acima não precisa desse princípio, porque $g(y) = a_0$ para todo $y \notin f(A),$ enquanto a injetividade determina a pré-imagem de todo $y \in f(A).$

A função $f$ é bijetora se e somente se admite uma inversa bilateral, isto é, uma função $g \colon B \to A$ que satisfaz ambas as identidades:

$$
g \circ f = \mathrm{id}_A \quad \text{e} \quad f \circ g = \mathrm{id}_B
$$

Uma inversa bilateral é única. Se $g_1$ é uma inversa à esquerda e $g_2$ é uma inversa à direita, a associatividade da composição dá:

$$
g_1 = g_1 \circ \mathrm{id}_B = g_1 \circ (f \circ g_2) = (g_1 \circ f) \circ g_2 = \mathrm{id}_A \circ g_2 = g_2
$$

A única inversa bilateral é a função inversa $f^{-1}.$

- - -

Inversas laterais não precisam ser únicas, e uma inversa à esquerda não precisa ser também uma inversa à direita da mesma função. Nos números naturais, seja $s$ a função sucessor e defina $p$ subtraindo um de todo argumento positivo:

$$
s(n) = n + 1, \qquad p(n) = \begin{cases} n - 1 & \text{se } n \geq 1 \\[6pt] 0 & \text{se } n = 0 \end{cases}
$$

Então $p(s(n)) = n$ para todo $n,$ logo $p \circ s = \mathrm{id}_{\mathbb{N}},$ enquanto $s(p(0)) = 1,$ logo $s \circ p \neq \mathrm{id}_{\mathbb{N}}.$ Assim, $s$ é injetora mas não sobrejetora, pois 0 não é um sucessor, enquanto $p$ é sobrejetora mas não injetora, pois $p(0) = p(1) = 0.$ Substituir o valor $p(0) = 0$ por qualquer outro número natural produz uma inversa à esquerda diferente de $s.$

## Comportamento sob composição

Sejam $f \colon A \to B$ e $g \colon B \to C,$ e considere a função composta $g \circ f \colon A \to C.$ Ambas as propriedades são preservadas pela composição.

Se $f$ e $g$ são injetoras e $g(f(x_1)) = g(f(x_2)),$ a injetividade de $g$ dá $f(x_1) = f(x_2)$ e a injetividade de $f$ dá $x_1 = x_2.$ Se $f$ e $g$ são sobrejetoras e $c \in C,$ algum $b \in B$ satisfaz $g(b) = c$ e algum $a \in A$ satisfaz $f(a) = b,$ logo $g(f(a)) = c.$ A composta de duas bijeções é, portanto, uma bijeção, com inversa:

$$
(g \circ f)^{-1} = f^{-1} \circ g^{-1}
$$

Apenas uma implicação recíproca vale para cada propriedade. Se $g \circ f$ é injetora, então $f(x_1) = f(x_2)$ dá $g(f(x_1)) = g(f(x_2))$ e, portanto, $x_1 = x_2,$ logo $f$ é injetora. Se $g \circ f$ é sobrejetora, todo $c \in C$ é $g(f(a))$ para algum $a,$ então $c$ está na imagem de $g$ e $g$ é sobrejetora.

As funções $s$ e $p$ da seção anterior mostram que as outras duas implicações recíprocas falham. Sua composta $p \circ s$ é a identidade de $\mathbb{N},$ que é bijetora, embora a função interna $s$ não seja sobrejetora e a função externa $p$ não seja injetora.

## Argumentos de contagem e cardinalidade

Para conjuntos finitos, as duas propriedades estão ligadas por contagem. Se $A$ e $B$ são finitos com $|A| > |B|,$ nenhuma função $A \to B$ é injetora, porque a injetividade colocaria $|A|$ imagens distintas dentro de um conjunto com menos de $|A|$ elementos. Essa afirmação é o princípio da casa dos pombos. Simetricamente, se $|A| < |B|,$ nenhuma função $A \to B$ é sobrejetora.

Quando os dois conjuntos finitos têm a mesma cardinalidade $n,$ as duas propriedades se tornam equivalentes. Uma função injetora $f \colon A \to B$ tem $|f(A)| = n,$ e um subconjunto de $B$ com $n$ elementos é o próprio $B,$ logo $f$ é sobrejetora. Se uma função sobrejetora $f$ não fosse injetora, dois argumentos compartilhariam um valor, o conjunto $f(A)$ teria menos de $n$ elementos, e a igualdade $f(A) = B$ falharia. Qualquer uma das propriedades, sozinha, portanto, implica que $f$ é bijetora. Para contar as injeções de um conjunto de $n$ elementos em um conjunto de $m$ elementos com $1 \leq n \leq m,$ fixe uma ordenação dos elementos do primeiro conjunto. O primeiro elemento tem $m$ imagens possíveis, o segundo tem $m - 1,$ e o último tem $m - n + 1.$ O número de injeções é, portanto:

$$
m(m - 1) \cdots (m - n + 1) = \frac{m!}{(m - n)!}
$$

Para $m = n$ essa contagem é o fatorial $n!,$ o número de bijeções de um conjunto de $n$ elementos nele mesmo. Essas bijeções formam o grupo simétrico sob composição.

- - -

A equivalência pode falhar para conjuntos infinitos. A função sucessor $s(n) = n + 1$ é injetora mas não sobrejetora como função de $\mathbb{N}$ nele mesmo, e a função $h(n) = \lfloor n/2 \rfloor$ é sobrejetora mas não injetora. Um conjunto com uma autofunção injetora que não é sobrejetora não pode ser finito. Tal conjunto é chamado de infinito de Dedekind.

As bijeções estendem a comparação de tamanhos além dos conjuntos finitos. Dois conjuntos são equipotentes quando existe uma bijeção entre eles, e a relação $|A| \leq |B|$ significa que existe uma injeção de $A$ em $B.$ O teorema de Cantor-Bernstein afirma que duas injeções em direções opostas produzem uma bijeção, então a relação é antissimétrica. Um conjunto é enumerável quando é finito ou equipotente a $\mathbb{N},$ e o verbete sobre cardinalidade e conjuntos enumeráveis desenvolve esses critérios e prova que $\mathbb{R}$ não é enumerável.

## As mesmas condições em outras estruturas

Uma aplicação entre estruturas algébricas é uma função entre os conjuntos subjacentes, então as definições acima se aplicam sem alteração. Para grupos e espaços vetoriais, um homomorfismo injetor é um monomorfismo, um homomorfismo sobrejetor é um epimorfismo, e um homomorfismo bijetor é um isomorfismo.

Para uma transformação linear $T \colon V \to W$ entre espaços vetoriais, a injetividade é determinada pelo núcleo. A linearidade dá $T(\mathbf{u}) - T(\mathbf{v}) = T(\mathbf{u} - \mathbf{v}),$ então a equação $T(\mathbf{u}) = T(\mathbf{v})$ se reduz a $T(\mathbf{u} - \mathbf{v}) = \mathbf{0}.$ O núcleo é a fibra sobre $\mathbf{0},$ e $T$ é injetora exatamente quando ele contém apenas o vetor nulo. Quando $V$ e $W$ são de dimensão finita com $\dim V = \dim W,$ o teorema do núcleo e da imagem mostra que injetividade e sobrejetividade são equivalentes, em analogia com funções entre conjuntos finitos de mesma cardinalidade.
