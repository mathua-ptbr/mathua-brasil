## Arredondar para baixo e arredondar para cima

Para todo número real $x,$ o piso de $x$ é o maior número inteiro que não excede $x,$ e o teto de $x$ é o menor número inteiro que não é menor que $x.$ Essas escolhas definem duas funções de $\mathbb{R}$ em $\mathbb{Z}:$

$$
\lfloor x \rfloor = \max\{\ n \in \mathbb{Z} \mid n \le x \ \} \qquad \lceil x \rceil = \min\{\ n \in \mathbb{Z} \mid x \le n \ \}
$$

Ambos os extremos existem. A propriedade arquimediana de $\mathbb{R}$ fornece um número inteiro acima de $x$ e um número inteiro abaixo de $x,$ de modo que ambos os conjuntos são não vazios. O primeiro conjunto é limitado superiormente e o segundo, inferiormente. Um conjunto não vazio de números inteiros limitado superiormente tem um maior elemento, e um limitado inferiormente tem um menor elemento.

As desigualdades a seguir caracterizam o número inteiro retornado por cada função. Para um número inteiro $n$ temos:

$$
\lfloor x \rfloor = n \iff n \le x < n + 1
$$

$$
\lceil x \rceil = n \iff n - 1 < x \le n
$$

Pela primeira equivalência, $\lfloor x \rfloor$ é o extremo esquerdo do único intervalo $[n, n+1)$ que contém $x.$ Pela segunda, $\lceil x \rceil$ é o extremo direito do único intervalo $(n-1, n]$ que contém $x.$ Aplicando-as a alguns números, obtemos:

$$
\lfloor 3{,}7 \rfloor = 3 \qquad \lfloor 4 \rfloor = 4 \qquad \lfloor \pi \rfloor = 3 \qquad \lfloor -3{,}7 \rfloor = -4
$$

$$
\lceil 3{,}7 \rceil = 4 \qquad \lceil 4 \rceil = 4 \qquad \lceil \pi \rceil = 4 \qquad \lceil -3{,}7 \rceil = -3
$$

Para argumentos negativos, arredondar para baixo significa deslocar-se para a esquerda ao longo da reta real e, portanto, afastar-se da origem. Como $-4 \le -3{,}7 < -3,$ o maior número inteiro que não excede $-3{,}7$ é $-4.$ Apagar os algarismos após a vírgula decimal fornece $-3,$ que é o teto de $-3{,}7.$

Nos números inteiros as duas funções são a identidade, pois $n \le n < n+1$ e $n - 1 < n \le n$ valem para todo $n \in \mathbb{Z}.$ Sua imagem comum é, portanto, todo o $\mathbb{Z},$ e nenhuma das funções é injetora, porque um intervalo de comprimento 1 é levado a um único número inteiro.

- - -

O gráfico de $y = \lfloor x \rfloor$ é uma escada com degraus de largura unitária e altura unitária. O piso é uma função definida por partes, constante com valor $n$ em cada intervalo $[n, n+1).$ Seu gráfico consiste em uma quantidade enumerável de segmentos horizontais, cada um contendo seu extremo esquerdo e não contendo seu extremo direito.

![A função piso é constante em cada intervalo $[n, n+1)$, onde assume o valor $n$. O ponto preenchido marca o valor atingido no extremo esquerdo.](/diagrams/algebrica/floor-and-ceiling-functions-1.svg)

O gráfico de $y = \lceil x \rceil$ tem a mesma forma de escada, com a convenção de extremos invertida. Em $(n-1, n]$ o teto é constante com valor $n,$ e cada segmento inclui seu extremo direito e exclui seu extremo esquerdo.

![](/diagrams/algebrica/floor-and-ceiling-functions-2.svg)

## A parte fracionária e o arredondamento para o inteiro mais próximo

A parte fracionária de $x$ é a diferença entre $x$ e seu piso:

$$
\{x\} = x - \lfloor x \rfloor
$$

Subtraindo $\lfloor x \rfloor$ dos três termos de $\lfloor x \rfloor \le x < \lfloor x \rfloor + 1$ obtemos o intervalo de variação da parte fracionária:

$$
0 \le \{x\} < 1
$$

Todo número real tem, portanto, a decomposição $x=\lfloor x\rfloor+\{x\}$ em um número inteiro e um número em $[0, 1).$ A decomposição é única. Se $x = m + s = m' + s'$ com $m, m' \in \mathbb{Z}$ e $s, s' \in [0, 1),$ então $m - m' = s' - s$ é um número inteiro estritamente entre $-1$ e 1, logo $m = m'$ e $s = s'.$

> A notação $\{x\}$ também é usada para o conjunto unitário que contém $x.$ Aqui $x \bmod 1$ denota a mesma quantidade que a parte fracionária, como mostrado na seção sobre divisão com resto.

- - -

A parte fracionária é zero exatamente nos números inteiros e tem período 1, pois $\{x+1\}=\{x\}$ para todo real $x.$ Seu gráfico é uma serra obtida subtraindo a escada do piso da função identidade.

![A parte fracionária repete o mesmo dente em cada intervalo $[n, n+1)$. Ela se anula nos números inteiros e se aproxima de 1 sem atingi-lo.](/diagrams/algebrica/floor-and-ceiling-functions-3.svg)

Apagar os algarismos após a vírgula decimal define o truncamento em direção ao zero, que é distinto tanto do piso quanto do teto em $\mathbb{R}.$ Ele é igual ao piso para $x \ge 0$ e ao teto para $x < 0,$ de modo que pode ser escrito com a função sinal como $\mathrm{sgn}(x)\lfloor|x|\rfloor.$ Uma conversão de real para inteiro que descarta a parte fracionária usa essa operação.

- - -

Aplicar um único piso a um argumento deslocado fornece o arredondamento para o inteiro mais próximo. Para um número real $x$ e um número inteiro $n$ temos:

$$
\left\lfloor x + \frac{1}{2} \right\rfloor = n \iff n \le x + \frac{1}{2} < n + 1 \iff n - \frac{1}{2} \le x < n + \frac{1}{2}
$$

O valor $n$ é retornado exatamente quando $x$ está no intervalo de raio $1/2$ centrado em $n,$ fechado à esquerda e aberto à direita. Logo $\lfloor x+1/2\rfloor$ é o inteiro mais próximo de $x,$ e um número que está exatamente na metade entre dois inteiros é enviado ao maior deles. A expressão companheira $\lceil x-1/2\rceil$ obedece a $n - 1/2 < x \le n + 1/2$ e resolve os empates em favor do menor inteiro. As duas convenções diferem em $x = 5/2:$

$$
\left\lfloor \frac{5}{2} + \frac{1}{2} \right\rfloor = 3 \qquad \left\lceil \frac{5}{2} - \frac{1}{2} \right\rceil = 2
$$

Ambos os inteiros estão à distância $1/2$ de $5/2,$ de modo que o empate é decidido pela escolha da fórmula e não pela proximidade.

## Reflexão e translação

Trocar o sinal do argumento permuta as duas funções. Para todo número real $x$ temos:

$$
\lfloor -x \rfloor = -\lceil x \rceil \qquad \lceil -x \rceil = -\lfloor x \rfloor
$$

Para provar a primeira identidade, faça $n=\lceil x\rceil,$ de modo que $n - 1 < x \le n.$ Multiplicar por $-1$ inverte ambas as desigualdades e fornece $-n \le -x < -n + 1,$ que é a desigualdade que caracteriza o piso de $-x.$ Logo $\lfloor -x\rfloor=-n=-\lceil x\rceil.$ Substituindo $x$ por $-x$ na identidade recém-provada obtemos a segunda. Geometricamente, a meia-volta em torno da origem leva a escada do piso na escada do teto.

O piso e o teto são iguais quando $x$ é um número inteiro e diferem em 1 caso contrário:

$$
\lceil x \rceil - \lfloor x \rfloor =
\begin{cases}
0 & \text{se } x \in \mathbb{Z} \\[6pt]
1 & \text{se } x \notin \mathbb{Z}
\end{cases}
$$

Para $x \in \mathbb{Z}$ ambas as funções retornam $x.$ Para $x \notin \mathbb{Z}$ a desigualdade $\lfloor x \rfloor \le x$ é estrita, logo $\lfloor x\rfloor<x<\lfloor x\rfloor+1.$ O número inteiro $\lfloor x \rfloor + 1$ está então acima de $x,$ e todo inteiro menor é no máximo $\lfloor x \rfloor,$ portanto abaixo de $x.$ O menor inteiro acima de $x$ é, portanto, $\lfloor x \rfloor + 1.$

- - -

Somar um número inteiro ao argumento soma o mesmo número inteiro ao valor de qualquer uma das funções. Para todo real $x$ e todo inteiro $k$ temos:

$$
\lfloor x + k \rfloor = \lfloor x \rfloor + k \qquad \lceil x + k \rceil = \lceil x \rceil + k
$$

Somar $k$ aos três termos de $\lfloor x \rfloor \le x < \lfloor x \rfloor + 1$ fornece $\lfloor x\rfloor+k\le x+k<\lfloor x\rfloor+k+1,$ e o número inteiro $\lfloor x \rfloor + k$ satisfaz a desigualdade que caracteriza $\lfloor x + k \rfloor.$ O argumento para o teto é idêntico. Isso estende a periodicidade observada acima a todo deslocamento inteiro, pois $\{x+k\}=\{x\}.$

A condição $k \in \mathbb{Z}$ é necessária. Para números reais arbitrários $x$ e $y,$ o piso da soma não precisa ser igual à soma dos pisos. Para $x = y = 1/2$ a soma $\lfloor x \rfloor + \lfloor y \rfloor$ é igual a 0, enquanto $\lfloor x+y\rfloor=1.$ Escrevendo $x=\lfloor x\rfloor+\{x\}$ e $y=\lfloor y\rfloor+\{y\}$ e usando a regra de translação, obtemos:

$$
\lfloor x + y \rfloor = \lfloor x \rfloor + \lfloor y \rfloor + \lfloor \{x\} + \{y\} \rfloor
$$

As duas partes fracionárias estão em $[0, 1),$ de modo que sua soma está em $[0, 2)$ e seu piso é 0 ou 1. O piso de uma soma excede, portanto, a soma dos pisos em no máximo uma unidade:

$$
\lfloor x \rfloor + \lfloor y \rfloor \le \lfloor x + y \rfloor \le \lfloor x \rfloor + \lfloor y \rfloor + 1
$$

## Comparar um piso ou um teto com um número inteiro

Quando um piso ou um teto é comparado com um número inteiro, o arredondamento às vezes pode ser descartado sem alterar o valor lógico da desigualdade. Quatro regras desse tipo valem para todo real $x$ e todo inteiro $n:$

$$
\begin{align}
\lfloor x \rfloor < n &\iff x < n \\[6pt]
n \le \lfloor x \rfloor &\iff n \le x \\[6pt]
n < \lceil x \rceil &\iff n < x \\[6pt]
\lceil x \rceil \le n &\iff x \le n
\end{align}
$$

A segunda regra decorre da definição do piso como maior elemento. Se $n \le \lfloor x \rfloor,$ então $n\le\lfloor x\rfloor\le x.$ Reciprocamente, se $n \le x,$ então o número inteiro $n$ pertence ao conjunto dos inteiros que não excedem $x,$ cujo maior elemento é $\lfloor x \rfloor,$ logo $n \le \lfloor x \rfloor.$ A primeira regra é a contrapositiva da segunda, pois a negação de $n \le t$ é $t < n.$ Para a terceira regra, use $\lceil x\rceil=-\lfloor-x\rfloor$ e aplique a primeira regra a $-x$ e $-n:$

$$
n < \lceil x \rceil \iff n < -\lfloor -x \rfloor \iff \lfloor -x \rfloor < -n \iff -x < -n \iff n < x
$$

A quarta regra é a contrapositiva da terceira.

- - -

As quatro combinações restantes são falsas. O valor $x = 3/2$ refuta todas elas:

+ $\lfloor 3/2\rfloor\le1$ vale, enquanto $3/2 \le 1$ falha.
+ $1 < 3/2$ vale, enquanto $1<\lfloor3/2\rfloor$ falha.
+ $2\le\lceil3/2\rceil$ vale, enquanto $2 \le 3/2$ falha.
+ $3/2 < 2$ vale, enquanto $\lceil3/2\rceil<2$ falha.

As regras válidas são aquelas em que o piso é limitado estritamente por cima ou fracamente por baixo, e o teto estritamente por baixo ou fracamente por cima. Toda falha vem de um valor de $x$ situado estritamente entre dois inteiros, onde o piso e o teto diferem. A direção deve, portanto, ser verificada antes de remover um piso ou um teto de uma desigualdade.

## Monotonicidade, saltos, diferenciação e integração

Nenhuma das funções é estritamente crescente, pois cada uma é constante em um intervalo de comprimento 1, mas ambas são não decrescentes. Se $x \le y,$ então $\lfloor x\rfloor\le x\le y,$ e a segunda regra de comparação aplicada ao número inteiro $\lfloor x \rfloor$ fornece $\lfloor x \rfloor \le \lfloor y \rfloor.$ De modo semelhante, $x\le y\le\lceil y\rceil,$ e a quarta regra aplicada ao número inteiro $\lceil y\rceil$ fornece $\lceil x\rceil\le\lceil y\rceil.$

O comportamento em um número inteiro $n$ decorre da constância nos intervalos adjacentes. À esquerda de $n$ o piso assume o valor $n-1,$ à direita assume o valor $n,$ e o valor em $n$ é o próprio $n:$

$$
\begin{align}
\lim_{x \to n^-} \lfloor x \rfloor &= n - 1 \\[6pt]
\lim_{x \to n^+} \lfloor x \rfloor &= n = \lfloor n \rfloor
\end{align}
$$

Os limites laterais são diferentes, de modo que todo número inteiro é uma descontinuidade de salto da função piso. Cada salto tem tamanho 1. O valor em um número inteiro coincide com o limite pela direita, logo o piso é contínuo à direita nesse ponto. O teto tem um salto de tamanho 1 em todo número inteiro, com limites laterais $n$ e $n+1,$ e seu valor coincide com o limite pela esquerda. Em um ponto não inteiro ambas as funções são localmente constantes e, portanto, contínuas.

O conjunto das descontinuidades é $\mathbb{Z},$ que é infinito enumerável. Uma função monótona em um intervalo pode ter no máximo uma quantidade enumerável de descontinuidades, e a função piso mostra que esse limite é atingido. A função sinal é descontínua em um ponto, a função piso em uma quantidade enumerável de pontos, e a função de Dirichlet em todos os pontos.

- - -

Em cada intervalo aberto $(n, n+1)$ a função piso é constante, logo é diferenciável ali com derivada zero. Em um número inteiro ela não tem derivada, pois a diferenciabilidade em um ponto exige continuidade nesse ponto.

Em todo intervalo fechado e limitado, a função piso é limitada e tem uma quantidade finita de descontinuidades, logo é integrável à Riemann. Em $[0, m]$ com $m$ um número inteiro positivo, a contribuição do degrau em $[k, k+1)$ é $k,$ e somando a progressão aritmética obtemos:

$$
\int_0^m \lfloor x \rfloor \ dx = \sum_{k=0}^{m-1} k = \frac{m(m-1)}{2}
$$

## Divisão com resto

Seja $a$ um número inteiro e $d$ um número inteiro positivo. O quociente $q$ e o resto $r$ da divisão euclidiana de $a$ por $d$ são:

$$
q = \left\lfloor \frac{a}{d} \right\rfloor \qquad r = a - d \left\lfloor \frac{a}{d} \right\rfloor
$$

A igualdade $a = qd + r$ vale por construção. As limitações sobre $r$ decorrem de $q \le a/d < q+1.$ A multiplicação pelo número positivo $d$ preserva as desigualdades e fornece $qd \le a < qd + d.$ Subtraindo $qd$ obtemos $0 \le r < d,$ de modo que $q$ e $r$ são o quociente e o resto dados pelo [algoritmo da divisão. O operador módulo é então:

$$
a \bmod d = a - d \left\lfloor \frac{a}{d} \right\rfloor
$$

O lado direito está definido para um dividendo real e um divisor real positivo. Para $d = 1$ ele é a parte fracionária, o que explica a notação alternativa $x \bmod 1$ para $\{x\}.$ Se o quociente é truncado em direção ao zero, o resto é zero ou tem o sinal do dividendo. Assim, dividir $-7$ por 5 deixa resto 3 sob a convenção do piso e $-2$ sob o truncamento.

- - -

O piso e o teto também dividem um número inteiro em duas metades quase iguais. Para todo inteiro $n$ temos:

$$
n = \left\lfloor \frac{n}{2} \right\rfloor + \left\lceil \frac{n}{2} \right\rceil
$$

A identidade de reflexão fornece $\lceil n/2\rceil=-\lfloor-n/2\rfloor,$ e $-n/2 = n/2 - n.$ Como $n$ é um número inteiro, a regra de translação fornece:

$$
\left\lceil \frac{n}{2} \right\rceil = -\left\lfloor \frac{n}{2} - n \right\rfloor = -\left( \left\lfloor \frac{n}{2} \right\rfloor - n \right) = n - \left\lfloor \frac{n}{2} \right\rfloor
$$

As duas metades diferem em 1 quando $n$ é ímpar e coincidem quando $n$ é par. Para $n \ge 0,$ o par ordenado $(\lfloor n/2\rfloor, \lceil n/2\rceil)$ é o único par $(a, b)$ de inteiros não negativos com $a + b = n$ e $0 \le b - a \le 1.$

O teto de um quociente de inteiros também tem uma expressão em termos do piso. Para um número inteiro $n$ e um número inteiro positivo $m$ temos:

$$
\left\lceil \frac{n}{m} \right\rceil = \left\lfloor \frac{n + m - 1}{m} \right\rfloor
$$

Escreva $n = qm + r$ com $0 \le r < m$ e use a regra de translação em ambos os lados, o que remove o número inteiro $q.$ O lado esquerdo se torna $q + \lceil r/m\rceil$ e o lado direito se torna $q+\lfloor(r+m-1)/m\rfloor.$ Para $r = 0$ os dois termos adicionados são $\lceil 0 \rceil = 0$ e $\lfloor (m-1)/m \rfloor = 0.$ Para $1 \le r < m$ o quociente $r/m$ está estritamente entre 0 e 1, logo seu teto é 1, e o número $(r+m-1)/m$ está em $[1, 2),$ logo seu piso também é 1.

## Contar múltiplos e reconhecer divisores

Seja $x$ um número real não negativo e $k$ um número inteiro positivo. O número de múltiplos positivos de $k$ que não excedem $x$ é:

$$
\left\lfloor \frac{x}{k} \right\rfloor
$$

Um número inteiro positivo $m$ satisfaz $mk \le x$ se e somente se $m \le x/k,$ e a segunda regra de comparação fornece $m \le \lfloor x/k \rfloor.$ Assim, os múltiplos positivos em questão são os números $mk$ com $1 \le m \le \lfloor x/k\rfloor,$ de modo que sua quantidade é $\lfloor x/k \rfloor.$ Por exemplo, $7 \cdot 12 = 84 \le 95 < 96 = 8 \cdot 12,$ logo exatamente sete múltiplos positivos de 12 não excedem 95.

A diferença entre a contagem até $n$ e a contagem até $n-1$ indica se $n$ é múltiplo de $k.$ Para números inteiros positivos $k$ e $n,$ considere a diferença:

$$
\left\lfloor \frac{n}{k} \right\rfloor - \left\lfloor \frac{n-1}{k} \right\rfloor
$$

Ela é igual a 1 quando $k$ divide $n$ e 0 caso contrário, pois os dois intervalos $1, \dots, n$ e $1, \dots, n-1$ diferem pelo único número inteiro $n.$ Somar a diferença em $k$ conta os divisores de $n$ no intervalo considerado:

$$
D(n) = \sum_{k=2}^{\lfloor \sqrt{n} \rfloor} \left( \left\lfloor \frac{n}{k} \right\rfloor - \left\lfloor \frac{n-1}{k} \right\rfloor \right)
$$

Um número composto $n \ge 2$ tem uma fatoração $n = k\ell$ com $1 < k \le \ell.$ O fator menor satisfaz $k^2 \le n$ e, portanto, está no intervalo $2 \le k \le \sqrt{n}.$ Um número primo não tem divisor nesse intervalo, logo, para $n \ge 2,$ o número inteiro $n$ é primo se e somente se $D(n) = 0.$ Essa fórmula é a divisão por tentativa escrita como uma soma e ainda exige cerca de $\sqrt{n}$ divisões.

## Contar os algarismos de um número inteiro escrito na base b

Um número inteiro positivo $n$ escrito na base $b,$ com $b$ um número inteiro maior que 1, tem uma expansão da forma:

$$
n = \sum_{k=0}^{d-1} a_k b^k
$$

Os algarismos $a_k$ são números inteiros no intervalo $0 \le a_k < b,$ e o algarismo inicial $a_{d-1}$ é não nulo. A condição sobre o algarismo inicial diz que $n$ tem exatamente $d$ algarismos, e é equivalente a um par de limitações. O menor número de $d$ algarismos é $b^{d-1},$ com algarismo inicial 1 e todos os outros algarismos iguais a zero. O maior é $b^d - 1,$ com todos os algarismos iguais a $b-1.$ Logo:

$$
b^{d-1} \le n < b^d
$$

O [logaritmo na base $b$ é crescente, logo aplicá-lo preserva as desigualdades e fornece $d-1\le\log_b n<d.$ Como $d-1$ é um número inteiro, ele é o piso de $\log_b n.$ Portanto:

$$
d = \lfloor \log_b n \rfloor + 1
$$

Como $b^{d-1},$ $n,$ e $b^d$ são números inteiros, as limitações são equivalentes a $b^{d-1}<n+1\le b^d.$ Passando a logaritmos obtemos $d-1<\log_b(n+1)\le d,$ de modo que a contagem de algarismos também tem a forma:

$$
d = \lceil \log_b (n+1) \rceil
$$

O deslocamento de uma unidade dentro do logaritmo não pode ser removido. Para $n = 100$ e $b = 10$ a expressão $\lceil\log_{10}100\rceil$ retorna 2, enquanto a contagem correta é 3. Essa discrepância ocorre exatamente nas potências da base.

> Para $n = 45$ e $b = 2,$ temos $\log_2 45 = 5{,}4918\ldots,$ logo $d = 6.$ A representação binária $101101_2$ confirma a contagem, pois $32 + 8 + 4 + 1 = 45.$

## Arredondar dentro e fora de uma função

Um arredondamento do argumento às vezes pode ser removido quando o valor da função também é arredondado. Um intervalo $I \subseteq \mathbb{R}$ é fechado sob o piso se $x \in I$ implica $\lfloor x \rfloor \in I.$

Seja $f: I \to \mathbb{R}$ contínua e estritamente crescente, e suponha que $f(x) \in \mathbb{Z}$ implica $x \in \mathbb{Z}$ para todo $x \in I.$ Então, para todo $x \in I:$

$$
\lfloor f(x) \rfloor = \lfloor f(\lfloor x \rfloor) \rfloor
$$

Faça $m = \lfloor x \rfloor.$ Se $x = m$ a identidade é imediata, então suponha $m < x < m + 1.$ O crescimento estrito fornece $f(m) < f(x),$ e a hipótese implica que $f(x)$ não é um número inteiro. Nenhum número inteiro pode estar estritamente entre $f(m)$ e $f(x).$ De fato, se $q \in \mathbb{Z}$ satisfizesse $f(m) < q < f(x),$ o teorema do valor intermediário forneceria um ponto $y \in (m, x)$ com $f(y) = q.$ A hipótese então faria de $y$ um número inteiro, embora $(m, x) \subset (m, m + 1)$ não contenha nenhum.

Seja $r = \lfloor f(x)\rfloor.$ Como $f(x)$ não é um número inteiro, $r < f(x).$ Se $f(m) < r,$ então $r$ seria um número inteiro estritamente entre $f(m)$ e $f(x),$ o que é impossível. Logo $r \le f(m),$ e portanto $r \le \lfloor f(m)\rfloor.$ Por outro lado, $f(m) < f(x)$ e a monotonicidade do piso fornecem $\lfloor f(m)\rfloor \le r.$ As duas desigualdades resultam em $\lfloor f(m)\rfloor = r = \lfloor f(x)\rfloor.$

Se $I$ é fechado sob o teto, o mesmo argumento fornece $\lceil f(x)\rceil=\lceil f(\lceil x\rceil)\rceil.$ Sob as hipóteses de continuidade e de valores inteiros acima, uma função $f$ estritamente decrescente satisfaz $\lceil f(x)\rceil=\lceil f(\lfloor x\rfloor)\rceil$ quando $I$ é fechado sob o piso, e $\lfloor f(x)\rfloor=\lfloor f(\lceil x\rceil)\rfloor$ quando $I$ é fechado sob o teto.

- - -

As funções nas aplicações a seguir são contínuas e estritamente crescentes, e cada domínio é fechado sob o piso. Resta verificar que $f$ assume valores inteiros apenas em argumentos inteiros. Sejam $m$ e $n$ números inteiros positivos e seja $b>1$ um número inteiro. As três identidades valem para $x \in \mathbb{R},$ $x \ge 0,$ e $x \ge 1,$ respectivamente:

$$
\begin{align}
\left\lfloor \frac{\lfloor x \rfloor}{n} \right\rfloor &= \left\lfloor \frac{x}{n} \right\rfloor \\[6pt]
\left\lfloor \sqrt[m]{\lfloor x \rfloor} \right\rfloor &= \left\lfloor \sqrt[m]{x} \right\rfloor \\[6pt]
\lfloor \log_b \lfloor x \rfloor \rfloor &= \lfloor \log_b x \rfloor
\end{align}
$$

Para a primeira identidade, $f(x) = x/n$ em $\mathbb{R}.$ Se $x/n$ é um número inteiro, então $x$ é múltiplo de $n$ e, portanto, um número inteiro. Para a segunda, $f(x) = x^{1/m}$ em $[0, +\infty).$ Se $\sqrt[m]{x}=k$ para um número inteiro $k,$ então $x = k^m.$ Para a terceira, $f(x) = \log_b x$ em $[1, +\infty).$ Se $\log_b x = k$ para um número inteiro $k,$ então $k \ge 0$ e $x = b^k.$ Assim, cada função assume valores inteiros apenas em argumentos inteiros.

Para um número inteiro não negativo $x,$ apagar dois algarismos decimais um de cada vez ou ambos de uma só vez fornece o mesmo resultado:

$$
\left\lfloor \frac{\lfloor x/10 \rfloor}{10} \right\rfloor = \left\lfloor \frac{x}{100} \right\rfloor
$$

- - -

Para todo número inteiro positivo $n$ e todo real $x,$ o piso de $nx$ é uma soma de pisos deslocados:

$$
\lfloor nx \rfloor = \sum_{k=0}^{n-1} \left\lfloor x + \frac{k}{n} \right\rfloor
$$

Seja $g(x)$ a diferença entre o lado direito e o lado esquerdo. Substituir $x$ por $x + 1/n$ desloca os índices na soma. O termo $\lfloor x \rfloor$ é removido e $\lfloor x+1\rfloor=\lfloor x\rfloor+1$ é adicionado, de modo que o lado direito aumenta em 1. O lado esquerdo se torna $\lfloor nx+1\rfloor=\lfloor nx\rfloor+1$ e também aumenta em 1. Logo $g$ tem período $1/n.$ Para $0 \le x < 1/n$ todo argumento $x + k/n$ com $0 \le k \le n-1$ está em $[0, 1)$ e $nx$ está em $[0, 1),$ de modo que todos os pisos se anulam e $g(x) = 0.$ A periodicidade estende a conclusão a todo número real.

O caso $n = 2$ se lê $\lfloor 2x\rfloor=\lfloor x\rfloor+\lfloor x+1/2\rfloor.$ A monotonicidade e a regra de translação limitam o segundo termo por $\lfloor x\rfloor\le\lfloor x+1/2\rfloor\le\lfloor x+1\rfloor=\lfloor x\rfloor+1,$ de modo que o piso de um argumento dobrado satisfaz:

$$
2 \lfloor x \rfloor \le \lfloor 2x \rfloor \le 2 \lfloor x \rfloor + 1
$$

## O expoente de um primo em um fatorial

Para um número primo $p$ e um número inteiro positivo $m,$ seja $v_p(m)$ o expoente de $p$ na fatoração de $m,$ de modo que $p^{v_p(m)}$ divide $m$ enquanto $p^{v_p(m)+1}$ não divide. Para todo número inteiro positivo $n,$ o expoente de $p$ no [fatorial $n!$ é uma soma de pisos:

$$
v_p(n!) = \sum_{k \ge 1} \left\lfloor \frac{n}{p^k} \right\rfloor
$$

Os termos são zero quando $p^k > n,$ de modo que a soma é finita; seus termos não nulos são aqueles com $1 \le k \le \lfloor \log_p n \rfloor.$ Para provar a fórmula, observe que $p^k$ divide $m$ exatamente para $k=1,\dots,v_p(m).$ Assim, $v_p(m)$ é o número de inteiros positivos $k$ tais que $p^k$ divide $m.$ O expoente de $p$ em $n!$ é a soma dos expoentes de seus fatores. Contar os pares $(m, k)$ com $1 \le m \le n$ e $p^k \mid m$ primeiro por $m$ e depois por $k$ fornece o mesmo total. Para um conjunto finito $S,$ seja $\#S$ seu número de elementos. A contagem dupla é:

$$
\begin{align}
v_p(n!) &= \sum_{m=1}^{n} v_p(m) \\[6pt]
&= \sum_{k \ge 1} \#\{\ 1 \le m \le n \mid p^k \mid m \ \} \\[6pt]
&= \sum_{k \ge 1} \left\lfloor \frac{n}{p^k} \right\rfloor
\end{align}
$$

A última igualdade é a contagem de múltiplos estabelecida acima, aplicada com divisor $p^k.$

- - -

O número de zeros no final da expansão decimal de $n!$ é o expoente de 10 em $n!,$ que é igual ao menor dos expoentes de 2 e de 5. Para todo $k \ge 1,$ a desigualdade $2^k \le 5^k$ fornece $\lfloor n/2^k\rfloor\ge\lfloor n/5^k\rfloor,$ logo $v_2(n!)\ge v_5(n!).$ Assim, o expoente de 5 determina o número de zeros finais. Para $n = 750:$

$$
\begin{align}
v_5(750!)
&= \left\lfloor \frac{750}{5} \right\rfloor + \left\lfloor \frac{750}{25} \right\rfloor + \left\lfloor \frac{750}{125} \right\rfloor + \left\lfloor \frac{750}{625} \right\rfloor \\[6pt]
&= 150 + 30 + 6 + 1 \\[6pt]
&= 187
\end{align}
$$

A soma correspondente para $p = 2$ é $743>187,$ logo $750!$ termina com exatamente 187 zeros. A valoração $v_p(n!)$ também tem uma forma fechada em termos da representação na base $p.$ Escreva $n = \sum_{i=0}^r a_i p^i,$ onde $0 \le a_i < p,$ e seja $s_p(n) = \sum_{i=0}^r a_i$ a soma dos algarismos. Invertendo a ordem do somatório na fórmula dos pisos, obtemos:

$$
\begin{align}
v_p(n!) &= \sum_{i=1}^r a_i (1 + p + \cdots + p^{i-1}) \\[6pt]
&= \sum_{i=1}^r a_i \frac{p^i - 1}{p - 1} \\[6pt]
&= \frac{n - s_p(n)}{p - 1}
\end{align}
$$

Para $n = 750$ e $p = 5$ a representação é $11000_5,$ cuja soma dos algarismos é 2, e a fórmula retorna $(750-2)/4 = 187,$ o mesmo valor da soma de pisos acima.

> O livro, Discrete Structures, de Andreas Klappenecker e Hyunyoung Lee, é recomendado para um tratamento detalhado das funções piso e teto. O livro está listado na bibliografia.
