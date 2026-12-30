## Definição

Seja $X_n = \{\ 1, 2, \ldots, n \ \}.$ Uma permutação de $X_n$ é uma bijeção $\sigma : X_n \to X_n.$ O conjunto de todas as permutações de $X_n,$ munido da composição de funções, é o grupo simétrico sobre $n$ elementos e é denotado por $S_n.$

Os axiomas de grupo decorrem das propriedades das funções. A composta de duas bijeções de $X_n$ é uma bijeção de $X_n,$ logo a composição é uma operação em $S_n.$ A composição é associativa, a aplicação identidade é o elemento neutro, e toda bijeção possui uma inversa que também é uma bijeção de $X_n.$ Portanto $S_n$ é um grupo. O teorema de Cayley afirma que todo grupo finito de ordem $n$ é isomorfo a um subgrupo de $S_n.$

A notação de duas linhas para uma permutação tem os argumentos na primeira linha e suas imagens na segunda:

$$\sigma = \begin{pmatrix} 1 & 2 & \cdots & n \\[6pt] \sigma(1) & \sigma(2) & \cdots & \sigma(n) \end{pmatrix}$$

A segunda linha é um rearranjo da primeira, e todo rearranjo desse tipo determina uma permutação. A imagem de 1 tem $n$ escolhas possíveis. Uma vez fixada essa imagem, a imagem de 2 tem $n - 1$ escolhas, e o número de escolhas diminui em uma unidade a cada passo. Assim, a ordem do grupo é o fatorial:

$$|S_n| = n!$$

## Composição e não comutatividade

A composição é lida da direita para a esquerda, então $\sigma \circ \tau$ significa que $\tau$ age primeiro e $\sigma$ age sobre o resultado. A ordem dos dois fatores importa. O menor grupo simétrico não abeliano é $S_3,$ que tem ordem 6. Seja $\sigma$ que envia $1 \mapsto 2,$ $2 \mapsto 3,$ $3 \mapsto 1,$ e seja $\tau$ que troca 1 e 2 e fixa $3:$

$$\sigma = \begin{pmatrix} 1 & 2 & 3 \\[6pt] 2 & 3 & 1 \end{pmatrix} \qquad \tau = \begin{pmatrix} 1 & 2 & 3 \\[6pt] 2 & 1 & 3 \end{pmatrix}$$

Para calcular $\sigma \circ \tau,$ acompanhamos cada elemento primeiro sob $\tau$ e depois sob $\sigma.$ O elemento 1 é enviado por $\tau$ a 2, e $\sigma$ envia 2 a 3, logo $1 \mapsto 3.$ O elemento 2 é enviado por $\tau$ a 1, e $\sigma$ envia 1 a 2, logo $2 \mapsto 2.$ O elemento 3 é fixado por $\tau,$ e $\sigma$ envia 3 a 1, logo $3 \mapsto 1.$ Portanto:

$$\sigma \circ \tau = \begin{pmatrix} 1 & 2 & 3 \\[6pt] 3 & 2 & 1 \end{pmatrix}$$

Inverter a ordem muda o resultado. Agora 1 é enviado por $\sigma$ a 2, e $\tau$ envia 2 a 1, logo $1 \mapsto 1.$ O elemento 2 é enviado por $\sigma$ a 3, que $\tau$ fixa, logo $2 \mapsto 3.$ O elemento 3 é enviado por $\sigma$ a 1, e $\tau$ envia 1 a 2, logo $3 \mapsto 2:$

$$\tau \circ \sigma = \begin{pmatrix} 1 & 2 & 3 \\[6pt] 1 & 3 & 2 \end{pmatrix}$$

Os dois resultados diferem, logo $S_3$ não é abeliano. Para $n \geq 3,$ defina as duas permutações acima de modo que fixem todos os elementos de 4 até $n.$ Suas compostas ainda diferem, logo $S_n$ não é abeliano. Os grupos $S_1$ e $S_2$ são abelianos, de ordens 1 e 2.

## Notação de ciclos

A representação em duas linhas lista todas as imagens de uma permutação. A notação de ciclos registra a sequência obtida ao aplicar a permutação repetidamente a um único elemento.

Sejam $a_1, a_2, \ldots, a_k$ elementos distintos de $X_n.$ O ciclo $(a_1\ a_2\ \cdots\ a_k)$ é a permutação que envia $a_1$ a $a_2,$ $a_2$ a $a_3,$ e assim por diante até $a_k,$ que é enviado de volta a $a_1,$ enquanto todo elemento fora da lista é fixado. Tal permutação é um $k$-ciclo, e $k$ é seu comprimento. Um 2-ciclo é uma transposição. Nesta notação, as permutações da seção anterior são $\sigma = (1\ 2\ 3)$ e $\tau = (1\ 2),$ e suas compostas são $\sigma \circ \tau = (1\ 3)$ e $\tau \circ \sigma = (2\ 3).$

O mesmo ciclo pode ser escrito de $k$ maneiras, pois qualquer um de seus elementos pode ser o ponto de partida: $(1\ 2\ 3),$ $(2\ 3\ 1)$ e $(3\ 1\ 2)$ denotam a mesma permutação.

Dois ciclos são disjuntos quando nenhum elemento aparece em ambos. Ciclos disjuntos comutam, pois cada um move apenas elementos que o outro fixa, de modo que aplicá-los em qualquer ordem produz os mesmos valores.

Toda permutação se decompõe em ciclos disjuntos. Comece por qualquer elemento $a,$ e forme a sequência $a, \sigma(a), \sigma^2(a), \ldots$ Como $X_n$ é finito, a sequência deve repetir-se, e a primeira repetição retorna a $a,$ pois $\sigma$ é injetora. Os termos anteriores a essa repetição formam um ciclo. Remover seus elementos de $X_n$ deixa um conjunto menor que $\sigma$ leva em si mesmo, e repetir o argumento esgota $X_n.$ A decomposição é única a menos da ordem dos fatores e da escolha do ponto de partida dentro de cada ciclo. Pontos fixos correspondem a ciclos de comprimento 1 e geralmente são omitidos.

Como exemplo, considere a permutação de $X_6$ dada por:

$$\rho = \begin{pmatrix} 1 & 2 & 3 & 4 & 5 & 6 \\[6pt] 3 & 5 & 1 & 4 & 2 & 6 \end{pmatrix}$$

Seguindo 1, obtemos $1 \mapsto 3 \mapsto 1,$ o que fecha o ciclo $(1\ 3).$ Seguindo 2, obtemos $2 \mapsto 5 \mapsto 2,$ o que fecha o ciclo $(2\ 5).$ Os elementos 4 e 6 são fixos. Portanto $\rho = (1\ 3)(2\ 5),$ um produto de duas transposições disjuntas.

A notação de ciclos também descreve os subgrupos de $S_n$ que vêm da geometria. Rotule os vértices de um $n$-ágono regular com $1, 2, \ldots, n$ em ordem cíclica. Cada simetria do polígono permuta os rótulos, o $n$-ciclo $(1\ 2\ \cdots\ n)$ corresponde à rotação de $2\pi/n,$ e a permutação que fixa 1 e inverte a ordem dos rótulos restantes corresponde à reflexão no eixo que passa pelo primeiro vértice. Essas duas permutações geram o grupo diedral $D_n,$ um subgrupo de $S_n$ de ordem $2n.$ Para $n = 3$ o subgrupo é todo o $S_3,$ enquanto para $n \geq 4$ ele é próprio, pois $n!$ excede $2n$ nesse intervalo.

## Ordem de uma permutação

A decomposição em ciclos determina a ordem de uma permutação como elemento de $S_n.$ Aplicar um $k$-ciclo $j$ vezes move cada um de seus elementos $j$ posições para frente ao longo do ciclo. O menor valor positivo de $j$ que devolve cada elemento à sua posição inicial é $k,$ logo um $k$-ciclo tem ordem $k.$

Para uma permutação geral $\sigma$ com ciclos disjuntos de comprimentos $k_1, k_2, \ldots, k_m,$ a potência $\sigma^j$ age sobre cada ciclo independentemente, pois ciclos disjuntos comutam. Assim, $\sigma^j$ é a identidade exatamente quando $j$ é múltiplo de todo $k_i,$ o que dá a ordem como o mínimo múltiplo comum:

$$\mathrm{ord}(\sigma) = \mathrm{lcm}(k_1, k_2, \ldots, k_m)$$

A permutação $\rho = (1\ 3)(2\ 5)$ tem ordem 2. Uma permutação de $X_5$ com um 2-ciclo e um 3-ciclo disjuntos tem ordem 6, que excede o comprimento de qualquer um dos ciclos.

## Transposições e o homomorfismo sinal

Toda permutação é um produto de transposições. Para um único ciclo, a identidade necessária é:

$$(a_1\ a_2\ \cdots\ a_k) = (a_1\ a_k)(a_1\ a_{k-1}) \cdots (a_1\ a_2)$$

O lado direito contém $k - 1$ transposições. Ele envia $a_1$ a $a_2,$ pois apenas o fator mais à direita move $a_1$ e os outros deixam $a_2$ fixo. Para $2 \leq i \leq k - 1,$ os fatores enviam $a_i$ a $a_1$ e depois $a_1$ a $a_{i+1}.$ Eles enviam $a_k$ a $a_1.$ Como toda permutação é um produto de ciclos disjuntos, toda permutação é um produto de transposições.

Uma fatoração em transposições não precisa ser única, e fatorações diferentes podem ter números diferentes de fatores. A paridade do número depende apenas da permutação. Para provar isso sem escolher uma fatoração, considere o polinômio em $n$ variáveis:

$$\Delta = \prod_{1 \leq i < j \leq n} (x_i - x_j)$$

Para uma permutação $\sigma,$ seja $\sigma \cdot \Delta$ o polinômio obtido substituindo cada variável $x_i$ por $x_{\sigma(i)}.$ Todo fator $x_{\sigma(i)} - x_{\sigma(j)}$ do resultado é igual a $\pm(x_k - x_l)$ para exatamente um par $k < l,$ e pares distintos $(i, j)$ dão pares distintos $(k, l)$ porque $\sigma$ é injetora. Os fatores de $\sigma \cdot \Delta$ são, portanto, os fatores de $\Delta$ a menos de sinal e a menos de ordem, o que dá $\sigma \cdot \Delta = \pm\Delta.$ Defina:

$$\mathrm{sgn}(\sigma) = \frac{\sigma \cdot \Delta}{\Delta} \in \{\ 1, -1 \ \}$$

A regra de substituição satisfaz $\sigma \cdot (\tau \cdot \Delta) = (\sigma \circ \tau) \cdot \Delta.$ Como $\tau \cdot \Delta$ é um múltiplo escalar de $\Delta,$ esse escalar não é alterado pela substituição. Logo $\mathrm{sgn}(\sigma \circ \tau) = \mathrm{sgn}(\sigma)\mathrm{sgn}(\tau),$ de modo que $\mathrm{sgn}$ é um homomorfismo de $S_n$ no grupo multiplicativo $\{\ 1, -1 \ \}.$ Esse homomorfismo é o homomorfismo sinal, e é sobrejetor para $n \geq 2.$

Uma transposição tem sinal $-1.$ Suponha que ela troque $k$ e $l.$ Todo fator que não envolve nem $x_k$ nem $x_l$ é fixado. Para cada $r \notin \{\ k, l \ \},$ os dois fatores associados aos pares $\{\ r, k \ \}$ e $\{\ r, l \ \}$ têm um produto que não é alterado pela troca. O fator associado a $\{\ k, l \ \}$ muda de sinal. Logo o polinômio inteiro muda de sinal. Combinando esse resultado com uma fatoração em transposições, obtemos $\mathrm{sgn}(\sigma) = (-1)^m$ sempre que $\sigma$ é um produto de $m$ transposições.

Uma permutação é par quando seu sinal é 1 e ímpar quando seu sinal é $-1.$ Como $\mathrm{sgn}(\sigma)$ depende apenas de $\sigma,$ quaisquer duas fatorações da mesma permutação em transposições têm números de fatores com a mesma paridade.

> Um $k$-ciclo é um produto de $k - 1$ transposições, logo é par quando $k$ é ímpar e ímpar quando $k$ é par. A paridade de um ciclo é oposta à paridade de seu comprimento, e o 3-ciclo $(1\ 2\ 3)$ é uma permutação par.

## O grupo alternado

O núcleo do homomorfismo sinal é o conjunto das permutações pares. Esse núcleo é um subgrupo normal de $S_n$ chamado grupo alternado sobre $n$ elementos e denotado por $A_n.$

Para $n \geq 2$ o homomorfismo sinal é sobrejetor sobre um grupo de ordem 2, logo $A_n$ tem índice 2 em $S_n.$ O teorema de Lagrange dá sua ordem:

$$|A_n| = \frac{n!}{2}$$

As permutações ímpares formam a outra classe lateral, que é $(1\ 2)A_n.$ Se $\pi$ é ímpar, então $(1\ 2) \circ \pi$ é par, logo $\pi$ pertence a $(1\ 2)A_n,$ e reciprocamente todo elemento dessa classe lateral é ímpar. O conjunto das permutações ímpares, portanto, não é um subgrupo, pois não contém a identidade.

Como exemplo, $A_3$ tem ordem 3 e consiste na identidade junto com os dois 3-ciclos $(1\ 2\ 3)$ e $(1\ 3\ 2),$ logo é cíclico. O grupo $A_4$ tem ordem 12 e é um contraexemplo à recíproca do teorema de Lagrange, pois não possui subgrupo de ordem 6.

## Conjugação e tipo de ciclo

A conjugação em $S_n$ reetiqueta as entradas de cada ciclo. Para uma permutação $\pi$ e um ciclo $(a_1\ a_2\ \cdots\ a_k),$ o conjugado é obtido aplicando $\pi$ a cada entrada:

$$\pi (a_1\ a_2\ \cdots\ a_k) \pi^{-1} = (\pi(a_1)\ \pi(a_2)\ \cdots\ \pi(a_k))$$

Para verificar isso, aplique o lado esquerdo a $\pi(a_i).$ Primeiro $\pi^{-1}$ retorna $a_i,$ depois o ciclo o envia a $a_{i+1},$ e por fim $\pi$ envia $a_{i+1}$ a $\pi(a_{i+1}),$ que é o valor do lado direito. Um elemento fora do ciclo à direita é enviado por $\pi^{-1}$ para fora do ciclo original, fixado por esse ciclo, e devolvido ao seu ponto de partida por $\pi.$

O tipo de ciclo de uma permutação é a lista dos comprimentos de seus ciclos disjuntos, escrita em ordem decrescente. A conjugação substitui cada ciclo por um ciclo de mesmo comprimento, logo preserva o tipo de ciclo. Reciprocamente, duas permutações com o mesmo tipo de ciclo são conjugadas. Defina $\pi$ mapeando cada entrada da primeira decomposição em ciclos para a entrada correspondente da segunda. A fórmula acima mostra então que $\pi$ conjuga a primeira permutação na segunda. As classes de conjugação de $S_n$ estão, portanto, em bijeção com os tipos de ciclo, isto é, com as partições do inteiro $n.$

As cinco partições de 4 correspondem às cinco classes de conjugação de $S_4:$ a identidade, as seis transposições, os três produtos de duas transposições disjuntas, os oito 3-ciclos e os seis 4-ciclos. O total é 24, a ordem do grupo.

> Todo subgrupo normal de $S_n$ é uma união de classes de conjugação, embora nem toda união de classes de conjugação seja um subgrupo. Em $S_4,$ a identidade e os três produtos de duas transposições disjuntas formam um subgrupo de ordem 4. Esse subgrupo é normal e isomorfo ao grupo de Klein.
