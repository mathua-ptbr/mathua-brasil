## Definição de subespaço

Um espaço vetorial $V$ sobre um corpo $F$ possui uma adição e uma multiplicação por escalar. Para um subconjunto $W \subseteq V,$ essas operações se restringem a $W$ apenas quando seus valores pertencem a $W.$ Os três subconjuntos a seguir falham nesse requisito de maneiras diferentes.

O primeiro quadrante $Q = \{\ (x, y) \in \mathbb{R}^2 \mid x \geq 0,\ y \geq 0 \ \}$ contém a soma de quaisquer dois de seus elementos, pois a soma de números não negativos é não negativa. Ele não é fechado em relação à multiplicação por escalar, porque $(-1)(1, 1) = (-1, -1)$ está fora de $Q.$

A união $U$ dos dois eixos coordenados contém $\alpha\mathbf{v}$ para todo $\mathbf{v} \in U$ e todo $\alpha \in \mathbb{R},$ pois todo múltiplo escalar de um vetor sobre qualquer um dos eixos está sobre esse eixo. Ela não é fechada em relação à adição, porque $(1, 0) + (0, 1) = (1, 1)$ não está sobre nenhum dos eixos.

A reta $r$ de equação $y = x + 1$ não contém a origem. Ela não pode ser um espaço vetorial sob as operações herdadas, porque todo espaço vetorial contém o vetor nulo.

As três falhas são independentes entre si. Nenhuma das condições de fechamento implica a outra, e nenhuma delas implica que o vetor nulo pertença ao subconjunto. Um subconjunto que contém o vetor nulo e satisfaz ambas as condições de fechamento é um subespaço.

Um subconjunto $W$ de um espaço vetorial $V$ sobre $F$ é um subespaço de $V$ quando $W$ é ele próprio um espaço vetorial sobre $F$ sob as operações herdadas de $V.$ Os subconjuntos $\{\ \mathbf{0} \ \}$ e $V$ são subespaços para todo $V.$ Esses são os subespaços triviais.

## O critério de subespaço

Verificar a definição contra todos os axiomas de espaço vetorial é desnecessário, pois a maioria dos axiomas são identidades que valem para todos os vetores de $V$ e, portanto, para os vetores de $W.$ A associatividade e a comutatividade da adição, as duas leis distributivas e a compatibilidade da multiplicação por escalar não exigem verificação adicional. Restam apenas verificar o fechamento em relação às duas operações e a pertinência do vetor nulo e dos inversos aditivos.

Um subconjunto $W \subseteq V$ é um subespaço precisamente quando as três condições a seguir são satisfeitas:

+ $\mathbf{0} \in W$
+ $\mathbf{u} + \mathbf{v} \in W$ para todos $\mathbf{u}, \mathbf{v} \in W$
+ $\alpha\mathbf{v} \in W$ para todo $\alpha \in F$ e $\mathbf{v} \in W$

A primeira condição garante que o vetor nulo pertence a $W.$ A terceira garante que cada inverso aditivo pertence a $W,$ pois $-\mathbf{v} = (-1)\mathbf{v}$ sempre que $\mathbf{v} \in W.$ A segunda e a terceira garantem que as duas operações estão bem definidas em $W.$

A primeira condição pode ser enfraquecida para a exigência de que $W$ seja não vazio. Escolhendo qualquer $\mathbf{v} \in W$ e aplicando a terceira condição com $\alpha = 0$ obtemos $0\mathbf{v} = \mathbf{0} \in W.$ Escrever a condição explicitamente nos permite descartar qualquer candidato que omita a origem.

As duas condições de fechamento se combinam em uma única, de modo que $W$ é um subespaço quando é não vazio e:

$$\alpha\mathbf{u} + \beta\mathbf{v} \in W \qquad \text{para todos } \mathbf{u}, \mathbf{v} \in W \text{ e todos } \alpha, \beta \in F$$

Com $\alpha = \beta = 1,$ a condição expressa o fechamento em relação à adição, e com $\beta = 0,$ ela expressa o fechamento em relação à multiplicação por escalar. A indução sobre o número de termos prova a mesma afirmação para toda combinação linear finita, de modo que um subespaço contém toda combinação linear de seus próprios elementos.

## Soluções de um sistema homogêneo

Seja $A$ uma matriz $m \times n$ com entradas reais. O conjunto solução do sistema homogêneo associado é:

$$\mathcal{S} = \{\ \mathbf{x} \in \mathbb{R}^n \mid A\mathbf{x} = \mathbf{0} \ \}$$

Como $A\mathbf{0} = \mathbf{0},$ a origem pertence a $\mathcal{S}.$ Para $\mathbf{x}, \mathbf{y} \in \mathcal{S}$ e $\alpha, \beta \in \mathbb{R},$ a aplicação linear $\mathbf{x} \mapsto A\mathbf{x}$ satisfaz:

$$A(\alpha\mathbf{x} + \beta\mathbf{y}) = \alpha A\mathbf{x} + \beta A\mathbf{y} = \mathbf{0}$$

O conjunto $\mathcal{S}$ é, portanto, um subespaço de $\mathbb{R}^n$ e é o núcleo da aplicação $\mathbf{x} \mapsto A\mathbf{x}.$ Se $r$ é o posto de $A,$ então após a eliminação de Gauss o sistema reduzido tem $n - r$ variáveis livres, e sua parametrização padrão tem um vetor de base para cada variável livre. Logo $\dim \mathcal{S} = n - r = n - \mathrm{rank}(A).$

O conjunto solução de um sistema $A\mathbf{x} = \mathbf{b}$ com $\mathbf{b} \neq \mathbf{0}$ não é um subespaço, pois $\mathbf{x} = \mathbf{0}$ não satisfaz a equação. O teorema de Rouché-Capelli determina se o sistema é solúvel. Se for e $\mathbf{x}_0$ for uma de suas soluções, o conjunto solução é a translação $\mathbf{x}_0 + \mathcal{S},$ cujos elementos têm a forma $\mathbf{x}_0 + \mathbf{s}$ com $\mathbf{s} \in \mathcal{S}.$

> Uma translação de um subespaço é chamada de subespaço afim. Retas e planos que não passam pela origem são subespaços afins, mas não são subespaços. Um sistema homogêneo tem um subespaço como conjunto solução, enquanto um sistema não homogêneo solúvel tem um subespaço afim como conjunto solução.

## Subespaços do plano e do espaço

Os subespaços de $\mathbb{R}^2$ são o subespaço nulo, as retas que passam pela origem e o próprio $\mathbb{R}^2.$ Se $W$ contém um vetor não nulo $\mathbf{v},$ então todo múltiplo $\alpha\mathbf{v}$ pertence a $W.$ Esses múltiplos formam a reta que passa pela origem com direção $\mathbf{v}.$ Se $W$ contém um segundo vetor $\mathbf{w}$ fora dessa reta, então $\mathbf{v}$ e $\mathbf{w}$ formam uma base de $\mathbb{R}^2,$ logo $W = \mathbb{R}^2.$

Os subespaços de $\mathbb{R}^3$ são o subespaço nulo, as retas que passam pela origem, os planos que passam pela origem e o próprio $\mathbb{R}^3.$ Cada um é o conjunto solução de um sistema homogêneo. Um plano tem equação $ax + by + cz = 0$ com $(a, b, c) \neq (0, 0, 0),$ e uma reta é o conjunto solução de duas equações independentes dessa forma.

A dimensão distingue esses casos. Todo subespaço de $\mathbb{R}^n$ tem uma dimensão $k$ com $0 \leq k \leq n$ e é linearmente isomorfo a $\mathbb{R}^k.$

## Subespaços de espaços de funções e de matrizes

Os polinômios de grau no máximo $n$ formam um subespaço do espaço de todos os polinômios com coeficientes em $F,$ porque toda soma e todo múltiplo escalar é ou o polinômio nulo ou tem grau no máximo $n.$ Os polinômios de grau exatamente $n$ não formam um subespaço, pois a soma de $x^n$ e $1 - x^n$ tem grau 0.

Dentro do espaço $M_n(\mathbb{R})$ das matrizes quadradas de ordem $n,$ as matrizes simétricas formam um subespaço, pois a transposição satisfaz $(\alpha A + \beta B)^{\mathrm{T}} = \alpha A^{\mathrm{T}} + \beta B^{\mathrm{T}},$ e o lado direito é igual a $\alpha A + \beta B$ quando ambas as matrizes são simétricas. As matrizes de traço zero formam um subespaço porque o traço é linear. As matrizes invertíveis não formam, pois a identidade $I$ e sua oposta $-I$ são ambas invertíveis, enquanto sua soma é a matriz nula.

Entre as funções $f : \mathbb{R} \to \mathbb{R},$ as contínuas formam um subespaço do espaço de todas as funções, porque somas e múltiplos escalares de funções contínuas são contínuos. O mesmo vale para as funções diferenciáveis, para as funções que se anulam em um ponto fixo $x_0$ e para as soluções de uma equação diferencial linear homogênea. As funções que satisfazem $f(x_0) = 1$ não formam um subespaço, pois a função nula não está entre elas.

## Interseção e união

Seja $\{\ W_i \ \}_{i \in I}$ uma família qualquer de subespaços de $V.$ Sua interseção contém $\mathbf{0},$ pois todo $W_i$ contém. Se $\mathbf{u}$ e $\mathbf{v}$ pertencem à interseção e $\alpha, \beta \in F,$ então $\alpha\mathbf{u} + \beta\mathbf{v}$ pertence a cada $W_i$ por fechamento, logo pertence à interseção. A interseção de qualquer família de subespaços, finita ou infinita, é, portanto, um subespaço.

A união se comporta de maneira diferente. Os dois eixos coordenados de $\mathbb{R}^2$ são subespaços cuja união não é, como mostra a soma de $(1, 0)$ e $(0, 1).$ De modo mais geral, suponha que $W_1$ e $W_2$ sejam subespaços e que nenhum contenha o outro. Escolha $\mathbf{u} \in W_1$ fora de $W_2$ e $\mathbf{v} \in W_2$ fora de $W_1.$ Se $\mathbf{u} + \mathbf{v}$ estivesse na união, digamos $\mathbf{u} + \mathbf{v} \in W_1,$ então $\mathbf{v} = (\mathbf{u} + \mathbf{v}) - \mathbf{u}$ estaria em $W_1,$ contra a escolha de $\mathbf{v},$ e o argumento simétrico descarta $\mathbf{u} + \mathbf{v} \in W_2.$ Assim, a união de dois subespaços é um subespaço se e somente se um deles contém o outro.

## A soma de dois subespaços

Dados dois subespaços $A$ e $B$ de $V,$ sua soma é:

$$A + B = \{\ \mathbf{a} + \mathbf{b} \mid \mathbf{a} \in A,\ \mathbf{b} \in B \ \}$$

Esse conjunto é um subespaço. Ele contém $\mathbf{0} = \mathbf{0} + \mathbf{0}.$ Para dois de seus elementos $\mathbf{a}_1 + \mathbf{b}_1$ e $\mathbf{a}_2 + \mathbf{b}_2,$ temos:

$$\alpha(\mathbf{a}_1 + \mathbf{b}_1) + \beta(\mathbf{a}_2 + \mathbf{b}_2) = (\alpha\mathbf{a}_1 + \beta\mathbf{a}_2) + (\alpha\mathbf{b}_1 + \beta\mathbf{b}_2)$$

O primeiro parêntese está em $A$ e o segundo em $B,$ logo o resultado pertence a $A + B.$ Escolhendo $\mathbf{b} = \mathbf{0}$ mostra que $A \subseteq A + B,$ e simetricamente $B \subseteq A + B,$ logo a soma contém a união. Qualquer subespaço $W$ que contenha tanto $A$ quanto $B$ contém cada $\mathbf{a} + \mathbf{b}$ por fechamento em relação à adição, logo contém $A + B.$ A soma é, assim, o menor subespaço que contém $A \cup B$ e é o subespaço gerado por essa união.

A definição se estende a uma quantidade finita de subespaços $A_1, \ldots, A_s,$ cuja soma consiste em todos os vetores $\mathbf{a}_1 + \cdots + \mathbf{a}_s$ com $\mathbf{a}_i \in A_i.$ Quando cada $A_i$ é a reta $F\mathbf{v}_i$ gerada por um único vetor, a soma é o subespaço gerado por $\mathbf{v}_1, \ldots, \mathbf{v}_s,$ de modo que o subespaço gerado por um conjunto finito é um caso particular de soma de subespaços.

Em $\mathbb{R}^3,$ dois planos distintos que passam pela origem se intersectam em uma reta e sua soma é o espaço todo, enquanto um plano e uma reta contida nele têm o próprio plano como soma. A interseção das duas parcelas determina a dimensão da soma.

## Fórmula de Grassmann

Para subespaços de dimensão finita $A$ e $B$ de um espaço vetorial $V$:

$$\dim(A + B) = \dim A + \dim B - \dim(A \cap B)$$

A demonstração começa com uma base $\{\ \mathbf{u}_1, \ldots, \mathbf{u}_k \ \}$ de $A \cap B.$ Como esse conjunto é linearmente independente em $A,$ ele pode ser estendido a uma base $\{\ \mathbf{u}_1, \ldots, \mathbf{u}_k, \mathbf{a}_1, \ldots, \mathbf{a}_p \ \}$ de $A.$ Ele também é linearmente independente em $B,$ logo pode ser estendido a uma base $\{\ \mathbf{u}_1, \ldots, \mathbf{u}_k, \mathbf{b}_1, \ldots, \mathbf{b}_q \ \}$ de $B.$ A união das duas bases é:

$$\mathcal{B} = \{\ \mathbf{u}_1, \ldots, \mathbf{u}_k, \mathbf{a}_1, \ldots, \mathbf{a}_p, \mathbf{b}_1, \ldots, \mathbf{b}_q \ \}$$

Esse conjunto é uma base de $A + B.$

Todo elemento de $A + B$ é a soma de um elemento de $A$ e um elemento de $B.$ Esses dois elementos são combinações lineares das bases correspondentes, logo $\mathcal{B}$ gera $A + B.$ Para provar a independência, suponha que uma combinação linear dos vetores de $\mathcal{B}$ se anule:

$$\sum_{i=1}^{k} \lambda_i\mathbf{u}_i + \sum_{j=1}^{p} \mu_j\mathbf{a}_j + \sum_{l=1}^{q} \nu_l\mathbf{b}_l = \mathbf{0}$$

Defina $\mathbf{w} = \sum_l \nu_l\mathbf{b}_l.$ A relação implica $\mathbf{w} = -\sum_i \lambda_i\mathbf{u}_i - \sum_j \mu_j\mathbf{a}_j,$ logo $\mathbf{w}$ pertence a $A.$ Sua definição também mostra que $\mathbf{w}$ pertence a $B.$ Portanto $\mathbf{w} \in A \cap B$ e $\mathbf{w} = \sum_i \delta_i\mathbf{u}_i$ para escalares $\delta_i$ adequados. As duas expressões para $\mathbf{w}$ implicam:

$$\sum_{i=1}^{k} \delta_i\mathbf{u}_i - \sum_{l=1}^{q} \nu_l\mathbf{b}_l = \mathbf{0}$$

Os vetores nessa relação são um subconjunto da base de $B,$ logo sua independência implica $\nu_l = 0$ para todo $l$ e $\delta_i = 0$ para todo $i.$ A relação original então se reduz a uma combinação nula da base de $A,$ logo $\lambda_i = 0$ e $\mu_j = 0.$ Todos os coeficientes se anulam, e $\mathcal{B}$ é independente.

A base $\mathcal{B}$ tem $k + p + q$ elementos, logo $\dim(A + B) = k + p + q.$ Como $\dim A = k + p$ e $\dim B = k + q,$ a soma $\dim A + \dim B = 2k + p + q$ conta os $k$ vetores da interseção duas vezes. Subtraindo $\dim(A \cap B) = k$ obtemos a fórmula.

- - -

Em $\mathbb{R}^4,$ defina os dois planos:

$$A = \mathrm{span}\{\ (1, 0, 1, 0),\ (0, 1, 0, 1) \ \}, \qquad B = \mathrm{span}\{\ (1, 1, 0, 0),\ (0, 0, 1, 1) \ \}$$

Um vetor de $A$ tem a forma $(a, b, a, b)$ e um vetor de $B$ tem a forma $(c, c, d, d).$ As duas formas são iguais apenas se $a = c,$ $b = c,$ $a = d$ e $b = d.$ Assim, todos os quatro parâmetros coincidem, e a interseção é a reta gerada por $(1, 1, 1, 1).$ Pela fórmula de Grassmann, $\dim(A + B) = 2 + 2 - 1 = 3,$ logo os dois planos geram um hiperplano de $\mathbb{R}^4$ em vez do espaço todo. Dois planos em um espaço de dimensão quatro também podem se intersectar apenas na origem, caso em que sua soma tem dimensão 4.

## Somas diretas

A decomposição de um vetor de $A + B$ como $\mathbf{a} + \mathbf{b}$ nem sempre é única. Em $\mathbb{R}^2,$ se $A = B = \mathbb{R}^2,$ o vetor $(1, 1)$ tem as decomposições $(1, 1) + (0, 0)$ e $(1, 0) + (0, 1).$ A unicidade da decomposição é uma condição sobre a interseção.

A soma $A + B$ é direta, escrita $A \oplus B,$ quando todo vetor de $A + B$ tem exatamente uma expressão $\mathbf{a} + \mathbf{b}$ com $\mathbf{a} \in A$ e $\mathbf{b} \in B.$ Isso acontece precisamente quando $A \cap B = \{\ \mathbf{0} \ \}.$ Se a interseção contém um vetor não nulo $\mathbf{w},$ então as expressões $\mathbf{w} + \mathbf{0}$ e $\mathbf{0} + \mathbf{w}$ são duas decomposições distintas de $\mathbf{w}.$ Reciprocamente, se $\mathbf{a}_1 + \mathbf{b}_1 = \mathbf{a}_2 + \mathbf{b}_2,$ então $\mathbf{a}_1 - \mathbf{a}_2 = \mathbf{b}_2 - \mathbf{b}_1$ é um vetor que está em ambos os subespaços, logo é nulo, e as duas decomposições coincidem.

A fórmula de Grassmann se reduz, nesse caso, a:

$$\dim(A \oplus B) = \dim A + \dim B$$

Assim, uma soma de dois subespaços de dimensão finita é direta exatamente quando $\dim(A + B) = \dim A + \dim B.$

Para mais de duas parcelas, a condição sobre as interseções dois a dois deixa de ser suficiente. A soma $A_1 + \cdots + A_s$ é direta quando a única decomposição do vetor nulo em termos $\mathbf{a}_i \in A_i$ é aquela com todos os termos iguais a $\mathbf{0}$:

$$\mathbf{0} = \mathbf{a}_1 + \cdots + \mathbf{a}_s \quad \Longrightarrow \quad \mathbf{a}_1 = \cdots = \mathbf{a}_s = \mathbf{0}$$

Esse requisito é equivalente à unicidade da decomposição de todo vetor da soma. Três retas distintas de $\mathbb{R}^2$ mostram por que a condição dois a dois é insuficiente. Sejam $A_1,$ $A_2$ e $A_3$ gerados por $(1, 0),$ $(0, 1)$ e $(1, 1)$ respectivamente. Quaisquer duas delas se intersectam apenas na origem, mas o vetor nulo tem a decomposição não trivial:

$$(1, 0) + (0, 1) - (1, 1) = (0, 0)$$

A soma das três retas tem, portanto, dimensão 2 em vez de 3. Para uma soma direta, cada $A_i$ deve intersectar a soma dos subespaços restantes apenas na origem.

## Complementos

Um subespaço $B$ de $V$ é um complemento do subespaço $A$ quando $V = A \oplus B,$ isto é, quando $A + B = V$ e $A \cap B = \{\ \mathbf{0} \ \}.$ Todo vetor de $V$ então se decompõe de maneira única em uma componente em $A$ e uma componente em $B.$

Em dimensão finita, um complemento sempre existe. Uma base $\{\ \mathbf{u}_1, \ldots, \mathbf{u}_k \ \}$ de $A$ pode ser estendida a uma base $\{\ \mathbf{u}_1, \ldots, \mathbf{u}_k, \mathbf{w}_1, \ldots, \mathbf{w}_{n-k} \ \}$ de $V.$ Seja $B$ o subespaço gerado pelos vetores adicionados. Todo vetor de $V$ é uma combinação linear dessa base. Seus coeficientes se dividem em uma parte em $A$ e uma parte em $B,$ logo $A + B = V.$ Se $\mathbf{x} \in A \cap B,$ então $\mathbf{x}$ tem uma expressão em termos dos $\mathbf{u}_i$ e outra em termos dos $\mathbf{w}_j.$ Subtraindo as duas expressões obtemos uma relação entre os vetores da base, logo a independência implica $\mathbf{x} = \mathbf{0}.$ As dimensões satisfazem:

$$\dim A + \dim B = \dim V$$

Os complementos não são únicos. Em $\mathbb{R}^2,$ o subespaço $A$ gerado por $(1, 0)$ tem toda outra reta que passa pela origem como complemento, incluindo as retas geradas por $(0, 1)$ e $(1, 1).$ Uma base de $A$ tem diferentes extensões a uma base de $V,$ e cada extensão determina um complemento de dimensão $\dim V - \dim A.$

## Somas diretas internas e externas

O símbolo $\oplus$ denota duas construções diferentes. Dados espaços vetoriais $V_1, \ldots, V_s$ sobre o mesmo corpo, não necessariamente subespaços de um espaço vetorial comum, sua soma direta externa é o produto cartesiano $V_1 \times \cdots \times V_s$ com operações componente a componente:

$$(\mathbf{v}_1, \ldots, \mathbf{v}_s) + (\mathbf{w}_1, \ldots, \mathbf{w}_s) = (\mathbf{v}_1 + \mathbf{w}_1, \ldots, \mathbf{v}_s + \mathbf{w}_s), \qquad \alpha(\mathbf{v}_1, \ldots, \mathbf{v}_s) = (\alpha\mathbf{v}_1, \ldots, \alpha\mathbf{v}_s)$$

Sua dimensão é a soma das dimensões dos fatores.

A soma direta interna, tratada acima, diz respeito a subespaços $A_1, \ldots, A_s$ de um mesmo espaço $V.$ A fórmula $(\mathbf{a}_1, \ldots, \mathbf{a}_s) \mapsto \mathbf{a}_1 + \cdots + \mathbf{a}_s$ define uma aplicação linear da soma direta externa dos $A_i$ em $V.$ Sua imagem é $A_1 + \cdots + A_s,$ e ela é injetora exatamente quando o vetor nulo tem apenas a decomposição trivial. Assim, a soma dos $A_i$ é direta precisamente quando essa aplicação é um isomorfismo da soma direta externa sobre $A_1 + \cdots + A_s.$
