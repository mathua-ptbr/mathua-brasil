> Conteúdo obtido de [Linear Algebra](https://hefferon.net/linearalgebra/) de Jim Hefferon, CC BY-SA 2.5

# Resolvendo Sistemas Lineares


Capítulo Um. Sistemas Lineares
deve ser igual ao número presente depois. Aplicando isso, por sua vez, aos elementos
C, H, N e O, obtemos este sistema.
7x = 7z
8x + 1y = 5z + 2w
1y = 3z
3y = 6z + 1w
Ambos os exemplos se resumem a resolver um sistema de equações. Em cada sistema,
as equações envolvem apenas a primeira potência de cada variável. Este capítulo mostra
como resolver qualquer sistema de equações desse tipo.
I.1
Método de Gauss

## 1.1 Definição Uma combinação linear de x1, . . . , xn tem a forma
a1x1 + a2x2 + a3x3 + · · · + anxn
onde os números a1, . . . , an ∈R são os coeficientes da combinação. Uma equação
linear nas variáveis x1, . . . , xn tem a forma a1x1 + a2x2 + a3x3 + · · · +
anxn = d onde d ∈R é a constante.
Uma n-upla (s1, s2, . . . , sn) ∈Rn é uma solução de, ou satisfaz, essa equação
se substituir os números s1, . . . , sn pelas variáveis produz uma afirmação verdadeira:
a1s1 + a2s2 + · · · + ansn = d. Um sistema de equações lineares
a1,1x1 + a1,2x2 + · · · + a1,nxn =
d1
a2,1x1 + a2,2x2 + · · · + a2,nxn =
d2
...
am,1x1 + am,2x2 + · · · + am,nxn = dm
tem a solução (s1, s2, . . . , sn) se essa n-upla for solução de todas as equações.

## 1.2 Exemplo A combinação 3x1 + 2x2 de x1 e x2 é linear. A combinação
3x2
1 + 2x2 não é uma função linear de x1 e x2, nem 3x1 + 2 sin(x2).
Normalmente tomamos x1, . . . , xn como diferentes entre si porque em uma
soma com repetições podemos reorganizar para tornar os elementos únicos, como em
2x + 3y + 4x = 6x + 3y. Às vezes incluímos termos com coeficiente zero, como
em x −2y + 0z, e outras vezes os omitimos, dependendo do que for conveniente.

Seção I. Resolvendo Sistemas Lineares

## 1.3 Exemplo O par ordenado (−1, 5) é uma solução deste sistema.
3x1 + 2x2 = 7
−x1 + x2 = 6
Em contraste, (5, −1) não é uma solução.
Encontrar o conjunto de todas as soluções é resolver o sistema. Não precisamos de adivinhação
nem de sorte; existe um algoritmo que sempre funciona. Esse algoritmo é o Método de
Gauss (ou eliminação gaussiana ou eliminação linear).

## 1.4 Exemplo Para resolver este sistema
3x3 = 9
x1 + 5x2 −2x3 = 2
3x1 + 2x2
= 3
transformamo-lo, passo a passo, até que esteja em uma forma que possamos resolver facilmente.
A primeira transformação reescreve o sistema trocando a primeira e a
terceira linha.
trocar a linha 1 com a linha 3
−→
3x1 + 2x2
= 3
x1 + 5x2 −2x3 = 2
3x3 = 9
A segunda transformação reescala a primeira linha por um fator de 3.
multiplicar a linha 1 por 3
−→
x1 + 6x2
= 9
x1 + 5x2 −2x3 = 2
3x3 = 9
A terceira transformação é a única não trivial neste exemplo. Multiplicamos mentalmente
ambos os lados da primeira linha por −1, somamos mentalmente isso à segunda linha
e escrevemos o resultado como a nova segunda linha.
somar −1 vez a linha 1 à linha 2
−→
x1 + 6x2
=
−x2 −2x3 = −7
3x3 =
Esses passos levaram o sistema a uma forma em que podemos facilmente encontrar o
valor de cada variável. A equação de baixo mostra que x3 = 3. Substituindo 3
por x3 na equação do meio, obtemos x2 = 1. Substituindo esses dois na
equação de cima, obtemos x1 = 3. Assim, o sistema tem uma solução única; o
conjunto solução é {(3, 1, 3)}.
Usaremos o Método de Gauss ao longo de todo o livro. Ele é rápido e fácil. Vamos
agora mostrar que ele também é seguro: o Método de Gauss nunca perde soluções nem
introduz soluções estranhas, de modo que uma tupla é solução do sistema
antes de aplicarmos o método se e somente se for solução depois.

Capítulo Um. Sistemas Lineares

## 1.5 Teorema (Método de Gauss) Se um sistema linear é transformado em outro por uma destas
operações
(1) uma equação é trocada com outra
(2) ambos os lados de uma equação são multiplicados por uma constante não nula
(3) uma equação é substituída pela soma dela mesma com um múltiplo de outra
então os dois sistemas têm o mesmo conjunto de soluções.
Cada uma das três operações tem uma restrição. Multiplicar uma linha por 0 não é
permitido porque, obviamente, isso pode mudar o conjunto solução. Da mesma forma, somar
um múltiplo de uma linha a ela mesma não é permitido porque somar −1 vez a linha a
ela mesma tem o efeito de multiplicar a linha por 0. E não permitimos trocar uma
linha com ela mesma, para facilitar alguns resultados no quarto capítulo. Além disso, é
inútil.
Prova Abordaremos aqui a operação de troca de equações. Os outros dois casos
são semelhantes e constituem o Exercício 33.
Considere um sistema linear.
a1,1x1 + a1,2x2 + · · · + a1,nxn = d1
...
ai,1x1 + ai,2x2 + · · · + ai,nxn = di
...
aj,1x1 + aj,2x2 + · · · + aj,nxn = dj
...
am,1x1 + am,2x2 + · · · + am,nxn = dm
A tupla (s1, . . . , sn) satisfaz este sistema se e somente se, substituindo os valores
das variáveis, os s pelos x, obtemos uma conjunção de afirmações verdadeiras:
a1,1s1+a1,2s2+· · ·+a1,nsn = d1 e . . . ai,1s1+ai,2s2+· · ·+ai,nsn = di e
. . . aj,1s1 +aj,2s2 +· · ·+aj,nsn = dj e . . . am,1s1 +am,2s2 +· · ·+am,nsn =
dm.
Em uma lista de afirmações unidas por ‘e’, podemos reorganizar a ordem das
afirmações. Assim, esse requisito é satisfeito se e somente se a1,1s1 + a1,2s2 + · · · +
a1,nsn = d1 e . . . aj,1s1 +aj,2s2 +· · ·+aj,nsn = dj e . . . ai,1s1 +ai,2s2 +
· · ·+ai,nsn = di e . . . am,1s1 +am,2s2 +· · ·+am,nsn = dm. Isso é exatamente
o requisito de que (s1, . . . , sn) resolva o sistema após a troca de linhas.
CQD

Seção I. Resolvendo Sistemas Lineares

## 1.6 Definição As três operações do Teorema 1.5 são as operações elementares de
redução, ou operações sobre linhas, ou operações gaussianas. Elas são
troca, multiplicação por um escalar (ou reescalonamento) e combinação de linhas.
Ao escrever os cálculos, abreviaremos ‘linha i’ por ‘ρi’ (esta é a letra grega
rô, pronunciada em voz alta como “linha”). Por exemplo, denotaremos
uma operação de combinação de linhas por kρi + ρj, com a linha que muda escrita
em segundo lugar. Para economizar escrita, muitas vezes combinaremos passos de adição quando eles usam o mesmo ρi, como no próximo exemplo.

## 1.7 Exemplo O Método de Gauss aplica sistematicamente as operações sobre linhas para resolver
um sistema. Aqui está um caso típico.
x + y
= 0
2x −y + 3z = 3
x −2y −z = 3
Começamos usando a primeira linha para eliminar o 2x na segunda linha e o x
na terceira. Para nos livrarmos do 2x, multiplicamos mentalmente toda a primeira linha por
−2, somamos isso à segunda linha e escrevemos o resultado como a nova segunda linha.
Para eliminar o x na terceira linha, multiplicamos a primeira linha por −1, somamos isso à
terceira linha e escrevemos o resultado como a nova terceira linha.
−2ρ1+ρ2
−→
−ρ1+ρ3
x +
y
= 0
−3y + 3z = 3
−3y −z = 3
Terminamos transformando o segundo sistema em um terceiro, onde a equação de baixo
envolve apenas uma incógnita. Fazemos isso usando a segunda linha para
eliminar o termo y da terceira linha.
−ρ2+ρ3
−→
x +
y
= 0
−3y +
3z = 3
−4z = 0
Agora encontrar a solução do sistema é fácil. A terceira linha dá z = 0. Substitua
isso de volta na segunda linha para obter y = −1. Em seguida, substitua de volta na primeira
linha para obter x = 1.

## 1.8 Exemplo Para o problema de Física do início deste capítulo, o Método de
Gauss dá isto.
40h + 15c = 100
−50h + 25c = 50
5/4ρ1+ρ2
−→
40h +
15c = 100
(175/4)c = 175
Então c = 4, e a substituição de volta dá h = 1. (Resolveremos o problema de
Química mais adiante.)

Capítulo Um. Sistemas Lineares

## 1.9 Exemplo A redução
x + y + z = 9
2x + 4y −3z = 1
3x + 6y −5z = 0
−2ρ1+ρ2
−→
−3ρ1+ρ3
x + y + z =
2y −5z = −17
3y −8z = −27
−(3/2)ρ2+ρ3
−→
x + y +
z =
2y −
5z =
−17
−(1/2)z = −(3/2)
mostra que z = 3, y = −1 e x = 7.
Como ilustrado acima, o objetivo do Método de Gauss é usar as operações elementares
de redução para preparar a substituição de volta.

## 1.10 Definição Em cada linha de um sistema, a primeira variável com coeficiente não nulo
é a variável líder da linha. Um sistema está na forma escalonada se cada variável líder
estiver à direita da variável líder na linha acima dela, exceto pela
variável líder na primeira linha, e quaisquer linhas com todos os coeficientes nulos estiverem
na parte inferior.

## 1.11 Exemplo Os três exemplos anteriores usaram apenas a operação de combinação
de linhas. Este sistema linear exige a operação de troca para colocá-lo na forma
escalonada porque, após a primeira combinação
x −y
= 0
2x −2y + z + 2w = 4
y
+ w = 0
2z + w = 5
−2ρ1+ρ2
−→
x −y
= 0
z + 2w = 4
y
+ w = 0
2z + w = 5
a segunda equação não tem y líder. Trocamo-la por uma linha mais abaixo que
tem y líder.
ρ2↔ρ3
−→
x −y
= 0
y
+ w = 0
z + 2w = 4
2z + w = 5
(Se houvesse mais de uma linha adequada abaixo da segunda, poderíamos
ter usado qualquer uma.) Com isso, o Método de Gauss prossegue como antes.
−2ρ3+ρ4
−→
x −y
=
y
+
w =
z +
2w =
−3w = −3
A substituição de volta dá w = 1, z = 2 , y = −1 e x = −1.

Seção I. Resolvendo Sistemas Lineares
Estritamente falando, para resolver sistemas lineares não precisamos da operação
de reescalonamento de linhas. Introduzimo-la aqui porque é conveniente e porque
a usaremos mais adiante neste capítulo como parte de uma variação do Método de Gauss, o
Método de Gauss-Jordan.
Todos os sistemas até agora têm o mesmo número de equações e incógnitas.
Todos eles têm uma solução e, para todos eles, há apenas uma solução. Terminamos
esta subseção vendo outras coisas que podem acontecer.

## 1.12 Exemplo Este sistema tem mais equações do que variáveis.
x + 3y =
2x + y = −3
2x + 2y = −2
O Método de Gauss também nos ajuda a entender este sistema, pois isto
−2ρ1+ρ2
−→
−2ρ1+ρ3
x +
3y =
−5y = −5
−4y = −4
mostra que uma das equações é redundante. A forma escalonada
−(4/5)ρ2+ρ3
−→
x +
3y =
−5y = −5
0 =
dá que y = 1 e x = −2. O ‘0 = 0’ reflete a redundância.
O Método de Gauss também é útil em sistemas com mais variáveis do que equações.
A próxima subseção tem muitos exemplos.
Outra maneira pela qual os sistemas lineares podem diferir dos exemplos mostrados acima
é que alguns sistemas lineares não têm solução única. Isso pode acontecer de
duas maneiras. A primeira é que um sistema pode não ter nenhuma solução.

## 1.13 Exemplo Compare o sistema do último exemplo com este.
x + 3y =
2x + y = −3
2x + 2y =
−2ρ1+ρ2
−→
−2ρ1+ρ3
x +
3y =
−5y = −5
−4y = −2
Aqui o sistema é inconsistente: nenhum par de números (s1, s2) satisfaz todas as três
equações simultaneamente. A forma escalonada torna a inconsistência óbvia.
−(4/5)ρ2+ρ3
−→
x +
3y =
−5y = −5
0 =
O conjunto solução é vazio.

Capítulo Um. Sistemas Lineares

## 1.14 Exemplo O sistema anterior tem mais equações do que incógnitas, mas isso
não é o que causa a inconsistência; o Exemplo 1.12 tem mais equações do que
incógnitas e ainda assim é consistente. Nem ter mais equações do que incógnitas é
necessário para a inconsistência, como vemos com este sistema inconsistente que tem o
mesmo número de equações e incógnitas.
x + 2y = 8
2x + 4y = 8
−2ρ1+ρ2
−→
x + 2y =
0 = −8
Em vez disso, a inconsistência tem a ver com a interação dos lados esquerdo e direito;
no primeiro sistema acima, o lado esquerdo da segunda equação é o dobro do primeiro, mas o
lado direito, a segunda constante, não é o dobro da primeira. Mais adiante teremos mais a
dizer sobre dependências entre as partes de um sistema.
A outra maneira pela qual um sistema linear pode não ter solução única, além
de não ter soluções, é ter muitas soluções.

## 1.15 Exemplo Neste sistema
x + y = 4
2x + 2y = 8
qualquer par de números que satisfaça a primeira equação também satisfaz a segunda. O
conjunto solução {(x, y) | x + y = 4} é infinito; alguns pares de exemplo são (0, 4),
(−1, 5) e (2,5, 1,5).
O resultado de aplicar o Método de Gauss aqui contrasta com o exemplo anterior
porque não obtemos uma equação contraditória.
−2ρ1+ρ2
−→
x + y = 4
0 = 0
Não se deixe enganar por esse exemplo: uma equação 0 = 0 não é o sinal de que um
sistema tem muitas soluções.

## 1.16 Exemplo A ausência de uma equação 0 = 0 não impede que um sistema tenha
muitas soluções diferentes. Este sistema está na forma escalonada, não tem 0 = 0, mas
tem infinitas soluções, incluindo (0, 1, −1), (0, 1/2, −1/2), (0, 0, 0) e
(0, −π, π) (qualquer terna cuja primeira componente é 0 e cuja segunda componente
é o negativo da terceira é uma solução).
x + y + z = 0
y + z = 0
Nem a presença de 0 = 0 significa que o sistema deve ter muitas
soluções. O Exemplo 1.12 mostra isso. Este sistema também mostra, pois não tem

Seção I. Resolvendo Sistemas Lineares
nenhuma solução, apesar de que na forma escalonada ele tem uma linha 0 = 0.
2x
−2z = 6
y + z = 1
2x + y −z = 7
3y + 3z = 0
−ρ1+ρ3
−→
2x
−2z = 6
y + z = 1
y + z = 1
3y + 3z = 0
−ρ2+ρ3
−→
−3ρ2+ρ4
2x
−2z =
y + z =
0 =
0 = −3
Em resumo, o Método de Gauss usa as operações sobre linhas para preparar um sistema para
a substituição de volta. Se algum passo mostrar uma equação contraditória, então podemos parar
com a conclusão de que o sistema não tem soluções. Se chegarmos à forma escalonada
sem uma equação contraditória, e cada variável for uma variável líder em sua
linha, então o sistema tem uma solução única e a encontramos por substituição de volta.
Finalmente, se chegarmos à forma escalonada sem uma equação contraditória, e não houver
uma solução única, isto é, pelo menos uma variável não for uma variável líder,
então o sistema tem muitas soluções.
A próxima subseção explora o terceiro caso. Veremos que tal sistema
deve ter infinitas soluções e descreveremos o conjunto solução.
Nota. Nos exercícios aqui, e no restante do livro, você deve justificar todas
as suas respostas. Por exemplo, se uma questão perguntar se um sistema tem
solução, então você deve justificar uma resposta sim produzindo a solução e
deve justificar uma resposta não mostrando que nenhuma solução existe.
Exercícios
1.17 Use o Método de Gauss para encontrar a solução única de cada sistema.
(a) 2x + 3y = 13
x −y = −1
(b)
x
−z = 0
3x + y
= 1
−x + y + z = 4

## 1.18 Cada sistema está na forma escalonada. Para cada um, diga se o sistema tem uma solução
única, nenhuma solução ou infinitas soluções.
(a) −3x +
2y = 0
−2y = 0
(b) x + y
= 4
y −z = 0
(c) x + y
= 4
y −z = 0
0 = 0
(d) x + y = 4
0 = 4
(e) 3x + 6y +
z = −0,5
−z =
2,5
(f) x −3y = 2
0 = 0
(g) 2x + 2y = 4
y = 1
0 = 4
(h) 2x + y = 0
(i) x −y = −1
0 =
0 =
(j) x + y −3z = −1
y −z =
z =
0 =

Capítulo Um. Sistemas Lineares
1.19 Use o Método de Gauss para resolver cada sistema ou concluir ‘muitas soluções’ ou ‘nenhuma
solução’.
(a) 2x + 2y = 5
x −4y = 0
(b) −x + y = 1
x + y = 2
(c) x −3y + z = 1
x + y + 2z = 14
(d)
−x −y = 1
−3x −3y = 2
(e)
4y + z = 20
2x −2y + z = 0
x
+ z = 5
x + y −z = 10
(f) 2x
+ z + w =
y
−w = −1
3x
−z −w =
4x + y + 2z + w =

## 1.20 Resolva cada sistema ou conclua ‘muitas soluções’ ou ‘nenhuma solução’. Use o Método de
Gauss.
(a) x + y + z = 5
x −y
= 0
y + 2z = 7
(b) 3x
+ z =
x −y + 3z =
x + 2y −5z = −1
(c)
x + 3y + z = 0
−x −y
= 2
−x + y + 2z = 8
1.21 Podemos resolver sistemas lineares por métodos diferentes do de Gauss. Um frequentemente ensinado
no ensino médio é resolver uma das equações para uma variável e então substituir a
expressão resultante nas outras equações. Em seguida, repetimos esse passo até que haja
uma equação com apenas uma variável. A partir disso obtemos o primeiro número da
solução e então obtemos o restante por substituição de volta. Esse método demora mais
que o Método de Gauss, pois envolve mais operações aritméticas, e também é
mais propenso a erros. Para ilustrar como ele pode levar a conclusões erradas,
usaremos o sistema
x + 3y =
2x + y = −3
2x + 2y =
do Exemplo 1.13.
(a) Resolva a primeira equação para x e substitua essa expressão na segunda
equação. Encontre o y resultante.
(b) Novamente resolva a primeira equação para x, mas desta vez substitua essa expressão
na terceira equação. Encontre este y.
Que passo extra um usuário desse método deve tomar para evitar concluir erroneamente que um
sistema tem solução?
1.22 Para quais valores de k não há soluções, há muitas soluções ou há uma solução única
para este sistema?
x −y = 1
3x −3y = k

## 1.23 Este sistema não é linear, pois diz sin α em vez de α
2 sin α −
cos β + 3 tan γ = 3
4 sin α + 2 cos β −2 tan γ = 10
6 sin α −3 cos β +
tan γ = 9
e ainda assim podemos aplicar o Método de Gauss. Faça isso. O sistema tem solução?
1.24 Que condições as constantes, os b, devem satisfazer para que cada um destes
sistemas tenha solução? Dica. Aplique o Método de Gauss e veja o que acontece com o
lado direito.

Seção I. Resolvendo Sistemas Lineares
(a)
x −3y = b1
3x + y = b2
x + 7y = b3
2x + 4y = b4
(b)
x1 + 2x2 + 3x3 = b1
2x1 + 5x2 + 3x3 = b2
x1
+ 8x3 = b3

## 1.25 Verdadeiro ou falso: um sistema com mais incógnitas do que equações tem pelo menos uma
solução. (Como sempre, para dizer ‘verdadeiro’ você deve provar, enquanto para dizer ‘falso’ você deve
produzir um contraexemplo.)

## 1.26 Qualquer problema de Química como o que inicia esta subseção, um problema de balanceamento
de reação, deve ter infinitas soluções?
1.27 Encontre os coeficientes a, b e c de modo que o gráfico de f(x) = ax2 + bx + c passe
pelos pontos (1, 2), (−1, 6) e (2, 3).

## 1.28 Após o Teorema 1.5, observamos que multiplicar uma linha por 0 não é permitido porque
isso poderia mudar um conjunto solução. Dê um exemplo de um sistema com conjunto solução S0
onde, após multiplicar uma linha por 0, o novo sistema tem conjunto solução S1 e S0 é
um subconjunto próprio de S1, isto é, S0 ̸= S1. Dê um exemplo onde S0 = S1.

## 1.29 O Método de Gauss funciona combinando as equações de um sistema para formar novas
equações.
(a) Podemos derivar a equação 3x −2y = 5 por uma sequência de passos de redução
gaussiana a partir das equações deste sistema?
x + y = 1
4x −y = 6
(b) Podemos derivar a equação 5x−3y = 2 com uma sequência de passos de redução
gaussiana a partir das equações deste sistema?
2x + 2y = 5
3x + y = 4
(c) Podemos derivar 6x −9y + 5z = −2 por uma sequência de passos de redução gaussiana
a partir das equações do sistema?
2x + y −z = 4
6x −3y + z = 5

## 1.30 Prove que, onde a, b, c, d, e são números reais com a ̸= 0, se esta equação linear
ax + by = c
tem o mesmo conjunto solução que esta
ax + dy = e
então elas são a mesma equação. E se a = 0?

## 1.31 Mostre que se ad −bc ̸= 0 então
ax + by = j
cx + dy = k
tem uma solução única.
1.32 No sistema
ax + by = c
dx + ey = f
cada uma das equações descreve uma reta no plano xy. Por raciocínio geométrico,
mostre que há três possibilidades: há uma solução única, não há
solução e há infinitas soluções.

Capítulo Um. Sistemas Lineares

## 1.33 Termine a prova do Teorema 1.5.

## 1.34 Existe um sistema linear de duas incógnitas cujo conjunto solução é todo o R2?
1.35 Alguma das operações usadas no Método de Gauss é redundante? Isto é, podemos
obter alguma das operações a partir de uma combinação das outras?

## 1.36 Prove que cada operação do Método de Gauss é reversível. Isto é, mostre que
se dois sistemas estão relacionados por uma operação sobre linhas S1 →S2 então há uma operação sobre linhas
para voltar S2 →S1.
? 1.37 [Anton] Uma caixa contendo moedas de 1, 5 e 10 centavos contém treze moedas com
um valor total de 83 centavos. Quantas moedas de cada tipo há na caixa? (Estas são
moedas dos EUA; uma moeda de 1 centavo vale 1 centavo, uma de 5 centavos vale 5 centavos e uma de 10 centavos vale 10 centavos.)
? 1.38 [Con. Prob. 1955] Quatro inteiros positivos são dados. Escolha quaisquer três dos
inteiros, encontre sua média aritmética e some esse resultado ao quarto inteiro.
Assim, obtêm-se os números 29, 23, 21 e 17. Um dos inteiros originais
é:
(a) 19
(b) 21
(c) 23
(d) 29
(e) 17
? 1.39 [Am. Math. Mon., jan. 1935] Ria disto: AHAHA + TEHE = TEHAW. Isso
resultou da substituição de uma letra-código para cada dígito de um exemplo simples de
adição, e é necessário identificar as letras e provar que a solução é única.
? 1.40 [Wohascum no. 2] O Conselho de Comissários do Condado de Wohascum, que tem
20 membros, recentemente teve de eleger um Presidente. Havia três candidatos (A, B
e C); em cada cédula os três candidatos deveriam ser listados em ordem de preferência,
sem abstenções. Descobriu-se que 11 membros, uma maioria, preferiam A a
B (assim, os outros 9 preferiam B a A). Da mesma forma, descobriu-se que 12 membros
preferiam C a A. Dados esses resultados, sugeriu-se que B deveria se retirar,
para possibilitar uma eleição de segundo turno entre A e C. No entanto, B protestou, e então
se descobriu que 14 membros preferiam B a C! O Conselho ainda não se recuperou
da confusão resultante. Dado que toda ordem possível de A, B, C apareceu
em pelo menos uma cédula, quantos membros votaram em B como sua primeira escolha?
? 1.41 [Am. Math. Mon., jan. 1963] “Este sistema de n equações lineares com n incógnitas”,
disse o Grande Matemático, “tem uma propriedade curiosa.”
“Céus!” disse o Pobre Tolo, “Qual é?”
“Observe”, disse o Grande Matemático, “que as constantes estão em progressão
aritmética.”
“Tudo fica tão claro quando você explica!” disse o Pobre Tolo. “Você quer dizer como
6x + 9y = 12 e 15x + 18y = 21?”
“Exatamente”, disse o Grande Matemático, pegando seu fagote. “De fato,
o sistema tem uma solução única. Você consegue encontrá-la?”
“Céus!” exclamou o Pobre Tolo, “estou perplexo.”
Você está?

Seção I. Resolvendo Sistemas Lineares
I.2
Descrevendo o Conjunto Solução
Um sistema linear com solução única tem um conjunto solução com um elemento. Um
sistema linear sem solução tem um conjunto solução vazio. Nesses casos,
o conjunto solução é fácil de descrever. Os conjuntos solução são um desafio de descrever apenas
quando contêm muitos elementos.

## 2.1 Exemplo Este sistema tem muitas soluções porque, na forma escalonada,
2x
+ z = 3
x −y −z = 1
3x −y
= 4
−(1/2)ρ1+ρ2
−→
−(3/2)ρ1+ρ3
2x
+
z =
−y −(3/2)z = −1/2
−y −(3/2)z = −1/2
−ρ2+ρ3
−→
2x
+
z =
−y −(3/2)z = −1/2
0 =
nem todas as variáveis são variáveis líderes. O Teorema 1.5 mostra que um (x, y, z)
satisfaz o primeiro sistema se e somente se satisfaz o terceiro. Assim, podemos descrever
o conjunto solução {(x, y, z) | 2x + z = 3 e x −y −z = 1 e 3x −y = 4} desta
maneira.
{(x, y, z) | 2x + z = 3 e −y −3z/2 = −1/2}
(∗)
Esta descrição é melhor porque tem duas equações em vez de três, mas não é
ótima porque ainda tem algumas interações difíceis de entender entre as
variáveis.
Para melhorá-la, use a variável que não lidera nenhuma equação, z, para descrever
as variáveis que lideram, x e y. A segunda equação dá y = (1/2)−(3/2)z
e a primeira equação dá x = (3/2)−(1/2)z. Assim, podemos descrever o conjunto solução
como este conjunto de ternas.
{((3/2) −(1/2)z, (1/2) −(3/2)z, z) | z ∈R}
(∗∗)
Comparado com (∗), a vantagem de (∗∗) é que z pode ser qualquer número real.
Isso torna a tarefa de decidir quais tuplas estão no conjunto solução muito mais fácil.
Por exemplo, tomando z = 2, mostra que (1/2, −5/2, 2) é uma solução.

## 2.2 Definição Em um sistema linear na forma escalonada, as variáveis que não são líderes
são livres.

## 2.3 Exemplo A redução de um sistema linear pode terminar com mais de uma variável

Capítulo Um. Sistemas Lineares
livre. O Método de Gauss neste sistema
x +
y + z −w =
y −z + w = −1
3x
+ 6z −6w =
−y + z −w =
−3ρ1+ρ3
−→
x +
y + z −w =
y −z + w = −1
−3y + 3z −3w =
−y + z −w =
3ρ2+ρ3
−→
ρ2+ρ4
x + y + z −w =
y −z + w = −1
0 =
0 =
deixa x e y líderes e tanto z quanto w livres. Para obter a descrição que
preferimos, trabalhamos de baixo para cima. Primeiro expressamos a variável líder y em termos
de z e w, como y = −1 + z −w. Subindo até a equação de cima, substituindo
y obtemos x + (−1 + z −w) + z −w = 1 e, resolvendo para x, resta x = 2 −2z + 2w.
O conjunto solução
{(2 −2z + 2w, −1 + z −w, z, w) | z, w ∈R}
(∗∗)
tem as variáveis líderes expressas em termos das variáveis que são livres.

## 2.4 Exemplo A lista de variáveis líderes pode pular algumas colunas. Após
esta redução
2x −2y
= 0
z + 3w = 2
3x −3y
= 0
x −y + 2z + 6w = 4
−(3/2)ρ1+ρ3
−→
−(1/2)ρ1+ρ4
2x −2y
= 0
z + 3w = 2
0 = 0
2z + 6w = 4
−2ρ2+ρ4
−→
2x −2y
= 0
z + 3w = 2
0 = 0
0 = 0
x e z são as variáveis líderes, não x e y. As variáveis livres são y e w
e, portanto, podemos descrever o conjunto solução como {(y, y, 2 −3w, w) | y, w ∈R}. Por
exemplo, (1, 1, 2, 0) satisfaz o sistema, tome y = 1 e w = 0. A quádrupla
(1, 0, 5, 4) não é uma solução, pois sua primeira coordenada não é igual à sua segunda.
Uma variável que usamos para descrever uma família de soluções é um parâmetro. Dizemos
que o conjunto solução do exemplo anterior é parametrizado por y e w.
Os termos ‘parâmetro’ e ‘variável livre’ não significam a mesma coisa. No
exemplo anterior, y e w são livres porque, no sistema na forma escalonada, elas não
lideram. Elas são parâmetros porque as usamos para descrever o conjunto de soluções.
Se, em vez disso, tivéssemos reescrito a segunda equação como w = 2/3 −(1/3)z, então as variáveis
livres ainda seriam y e w, mas os parâmetros seriam y e z.

Seção I. Resolvendo Sistemas Lineares
No restante deste livro, resolveremos sistemas lineares levando-os à
forma escalonada e então parametrizando com as variáveis livres.

## 2.5 Exemplo Este é outro sistema com infinitas soluções.
x + 2y
= 1
2x
+ z
= 2
3x + 2y + z −w = 4
−2ρ1+ρ2
−→
−3ρ1+ρ3
x +
2y
= 1
−4y + z
= 0
−4y + z −w = 1
−ρ2+ρ3
−→
x +
2y
= 1
−4y + z
= 0
−w = 1
As variáveis líderes são x, y e w. A variável z é livre. Observe que,
embora haja infinitas soluções, o valor de w não varia, mas é constante w = −1. Para parametrizar, escreva
w em termos de z com w = −1 + 0z.
Então y = (1/4)z. Substitua y na primeira equação para obter x = 1 −(1/2)z.
O conjunto solução é {(1 −(1/2)z, (1/4)z, z, −1) | z ∈R}.
Parametrizar conjuntos solução mostra que sistemas com variáveis livres têm
infinitas soluções. Por exemplo, acima z assume todos os infinitos valores
reais, cada um associado a uma solução diferente.
Terminamos esta subseção desenvolvendo uma notação simplificada para sistemas lineares
e seus conjuntos solução.

## 2.6 Definição Uma matriz m×n é um arranjo retangular de números com m linhas
e n colunas. Cada número na matriz é uma entrada.
Normalmente denotamos uma matriz com uma letra romana maiúscula. Por exemplo,
A =

2,2
−7
!
tem 2 linhas e 3 colunas e, portanto, é uma matriz 2×3. Leia isso em voz alta como “dois por
três”; o número de linhas é sempre declarado primeiro. (A matriz tem parênteses
em volta dela para que, quando duas matrizes estiverem adjacentes, possamos dizer onde uma termina e
a outra começa.) Nomeamos as entradas da matriz com a letra minúscula correspondente,
de modo que a entrada na segunda linha e primeira coluna do arranjo acima
é a2,1 = 3. Observe que a ordem dos índices importa: a1,2 ̸= a2,1, pois
a1,2 = 2,2. Denotamos o conjunto de todas as matrizes m×n por Mm×n.
Fazemos o Método de Gauss usando matrizes essencialmente da mesma maneira que
fizemos para sistemas de equações: a entrada líder de uma linha da matriz é sua primeira entrada não nula
(se houver) e realizamos operações sobre linhas para chegar à forma escalonada
de matriz, onde as entradas líderes nas linhas inferiores estão à direita daquelas nas linhas

Capítulo Um. Sistemas Lineares
acima. Gostamos da notação matricial porque ela alivia a carga burocrática, a cópia
das variáveis e a escrita dos + e =.

## 2.7 Exemplo Podemos abreviar este sistema linear
x + 2y
= 4
y −z = 0
x
+ 2z = 4
com esta matriz.



−1



A barra vertical lembra ao leitor a diferença entre os coeficientes do
lado esquerdo do sistema e as constantes do lado direito. Com uma barra, esta é
uma matriz aumentada.



−1



−ρ1+ρ3
−→



−1
−2



2ρ2+ρ3
−→



−1



A segunda linha representa y −z = 0 e a primeira linha representa x + 2y = 4, então
o conjunto solução é {(4 −2z, z, z) | z ∈R}.
A notação matricial também esclarece as descrições dos conjuntos solução. O
{(2 −2z + 2w, −1 + z −w, z, w) | z, w ∈R} do Exemplo 2.3 é difícil de ler. Vamos reescrevê-lo
para agrupar todas as constantes, todos os coeficientes de z e
todos os coeficientes de w. Escrevemo-los verticalmente, em matrizes de uma coluna.
{





−1




+





−2




· z +





−1




· w | z, w ∈R}
Por exemplo, a linha de cima diz que x = 2 −2z + 2w e a segunda linha diz
que y = −1 + z −w. (Nossa próxima seção dá uma interpretação geométrica que
nos ajudará a visualizar os conjuntos solução.)

## 2.8 Definição Um vetor coluna, muitas vezes chamado apenas de vetor, é uma matriz com uma
única coluna. Uma matriz com uma única linha é um vetor linha. As entradas de
um vetor às vezes são chamadas de componentes. Um vetor coluna ou linha cujas
componentes são todas zero é um vetor nulo.
Os vetores são uma exceção à convenção de representar matrizes com
letras romanas maiúsculas. Usamos letras romanas ou gregas minúsculas com uma

Seção I. Resolvendo Sistemas Lineares
seta sobrepostas: ⃗a, ⃗b, . . . ou ⃗α, ⃗β, . . . (negrito também é comum: a ou α). Por exemplo,
este é um vetor coluna com uma terceira componente igual a 7.
⃗v =






Um vetor nulo é denotado ⃗0. Há muitos vetores nulos diferentes, o vetor nulo de uma
posição, o vetor nulo de duas posições etc., mas, ainda assim, muitas vezes diremos
“o” vetor nulo, esperando que o tamanho fique claro pelo contexto.

## 2.9 Definição A equação linear a1x1 +a2x2 + · · · +anxn = d com incógnitas
x1, . . . , xn é satisfeita por
⃗s =



s1
...
sn



se a1s1 + a2s2 + · · · + ansn = d. Um vetor satisfaz um sistema linear se satisfizer
cada equação do sistema.
O estilo de descrição dos conjuntos solução que usamos envolve somar os
vetores e também multiplicá-los por números reais. Antes de darmos os exemplos
mostrando o estilo, primeiro precisamos definir essas operações.

## 2.10 Definição A soma vetorial de ⃗u e ⃗v é o vetor das somas.
⃗u +⃗v =



u1
...
un


+



v1
...
vn


=



u1 + v1
...
un + vn



Observe que, para a adição estar definida, os vetores devem ter o mesmo
número de entradas. Essa adição entrada por entrada funciona para qualquer par de matrizes,
não apenas vetores, desde que tenham o mesmo número de linhas e colunas.

## 2.11 Definição A multiplicação escalar do número real r pelo vetor ⃗v
é o vetor dos múltiplos.
r ·⃗v = r ·



v1
...
vn


=



rv1
...
rvn



Assim como a operação de adição, a operação de multiplicação escalar
entrada por entrada se estende além dos vetores para se aplicar a qualquer matriz.

Capítulo Um. Sistemas Lineares
Escrevemos a multiplicação escalar como r · ⃗v ou ⃗v · r, e às vezes até
omitimos o símbolo ‘·’: r⃗v. (Não se refira à multiplicação escalar como ‘produto escalar’
porque esse nome é de uma operação diferente.)

## 2.12 Exemplo





+



−1


=



2 + 3
3 −1
1 + 4


=






7 ·





−1
−3




=





−7
−21





Observe que as definições de adição e multiplicação escalar concordam onde
se sobrepõem; por exemplo, ⃗v +⃗v = 2⃗v.
Com essas definições, estamos prontos para usar a notação matricial e vetorial tanto para
resolver sistemas quanto para expressar a solução.

## 2.13 Exemplo Este sistema
2x + y
−w
= 4
y
+ w + u = 4
x
−z + 2w
= 0
reduz desta maneira.



−1
−1



−(1/2)ρ1+ρ3
−→



−1
−1/2
−1
5/2
−2



(1/2)ρ2+ρ3
−→



−1
−1
1/2



O conjunto solução é {(w + (1/2)u, 4 −w −u, 3w + (1/2)u, w, u) | w, u ∈R}. Escrevemos
isso na forma vetorial.
{







x
y
z
w
u







=














+







−1







w +







1/2
−1
1/2







u | w, u ∈R}
Observe como a notação vetorial destaca os coeficientes de cada parâmetro. Por
exemplo, a terceira linha da forma vetorial mostra claramente que, se u é fixado, então z
aumenta três vezes mais rápido que w. Outra coisa mostrada claramente é que definir

Seção I. Resolvendo Sistemas Lineares
tanto w quanto u como zero dá que







x
y
z
w
u







=














é uma solução particular do sistema linear.

## 2.14 Exemplo Da mesma forma, o sistema
x −y + z = 1
3x
+ z = 3
5x −2y + 3z = 5
reduz



−1
−2



−3ρ1+ρ2
−→
−5ρ1+ρ3



−1
−2
−2



−ρ2+ρ3
−→



−1
−2



para dar um conjunto solução com um parâmetro.
{





+



−1/3
2/3


z | z ∈R}
Como no exemplo anterior, o vetor não associado ao parâmetro






é uma solução particular do sistema.
Antes dos exercícios, consideraremos o que realizamos e o que faremos no restante
do capítulo. Até agora fizemos a mecânica do Método de Gauss. Não paramos para
considerar nenhuma das questões que surgem, exceto pela prova do Teorema 1.5, que justifica
o método mostrando que ele dá as respostas corretas.
Por exemplo, podemos sempre descrever conjuntos solução como acima, com um vetor de solução
particular somado a uma combinação linear irrestrita de alguns outros vetores?

Capítulo Um. Sistemas Lineares
Observamos que os conjuntos solução descritos dessa maneira têm infinitos
membros, então responder a essa pergunta nos diria sobre o tamanho dos conjuntos solução.
A subseção seguinte mostra que a resposta é “sim”. A segunda seção deste capítulo
então usa essa resposta para descrever a geometria dos conjuntos solução.
Outras questões surgem da observação de que podemos fazer o Método de Gauss
de mais de uma maneira (por exemplo, ao trocar linhas, podemos ter uma escolha
de linhas para trocar). O Teorema 1.5 diz que devemos obter o mesmo conjunto solução
independentemente de como prosseguirmos, mas se fizermos o Método de Gauss de duas maneiras, devemos
obter o mesmo número de variáveis livres em cada sistema na forma escalonada? Essas
devem ser as mesmas variáveis, isto é, é impossível resolver um problema de uma maneira para obter
y e w livres e resolvê-lo de outra maneira para obter y e z livres? A terceira seção
deste capítulo responde “sim”, que, a partir de qualquer sistema linear inicial, todas as versões
derivadas na forma escalonada têm as mesmas variáveis livres.
Assim, ao final do capítulo, teremos não apenas uma base sólida na
prática do Método de Gauss, mas também uma base sólida na
teoria. Saberemos exatamente o que pode e o que não pode acontecer em uma redução.
Exercícios
2.15 Encontre a entrada indicada da matriz, se estiver definida.
A =
1
−1

(a) a2,1
(b) a1,2
(c) a2,2
(d) a3,1
2.16 Dê o tamanho de cada matriz.
(a)
1

(b)


−1
−1


(c)
 5

2.17 Faça a operação vetorial indicada, se estiver definida.
(a)



+




(b) 5
 4
−1

(c)



−




(d) 7
2

+ 9
3

(e)
1

+




(f) 6



−4



+ 2




2.18 Resolva cada sistema usando notação matricial.
Expresse a solução usando vetores.
(a) 3x + 6y = 18
x + 2y = 6
(b) x + y =
x −y = −1
(c)
x1
+ x3 = 4
x1 −x2 + 2x3 = 5
4x1 −x2 + 5x3 = 17
(d) 2a + b −c = 2
2a
+ c = 3
a −b
= 0
(e)
x + 2y −z
= 3
2x + y
+ w = 4
x −y + z + w = 1
(f)
x
+ z + w = 4
2x + y
−w = 2
3x + y + z
= 7

## 2.19 Resolva cada sistema usando notação matricial. Dê cada conjunto solução em notação
vetorial.

Seção I. Resolvendo Sistemas Lineares
(a) 2x + y −z = 1
4x −y
= 3
(b) x
−z
= 1
y + 2z −w = 3
x + 2y + 3z −w = 7
(c)
x −
y + z
= 0
y
+ w = 0
3x −2y + 3z + w = 0
−y
−w = 0
(d)
a + 2b + 3c + d −e = 1
3a −b + c + d + e = 3

## 2.20 Resolva cada sistema usando notação matricial.
Expresse o conjunto solução usando
vetores.
(a)
3x + 2y + z = 1
x −y + z = 2
5x + 5y + z = 0
(b)
x + y −2z =
x −y
= −3
3x −y −2z = −6
2y −2z =
(c) 2x −y −z + w =
x + y + z
= −1
(d)
x + y −2z =
x −y
= −3
3x −y −2z =
2.21 O vetor está no conjunto. Qual valor dos parâmetros produz esse vetor?
(a)
 5
−5

, {
 1
−1

k | k ∈R}
(b)


−1

, {


−2

i +



j | i, j ∈R}
(c)


−4

, {



m +



n | m, n ∈R}

## 2.22 Decida se o vetor está no conjunto.
(a)
 3
−1

, {
−6

k | k ∈R}
(b)
5

, {
 5
−4

j | j ∈R}
(c)


−1

, {


−7

+


−1

r | r ∈R}
(d)



, {



j +


−3
−1

k | j, k ∈R}

## 2.23 [Cleary] Um fazendeiro com 1200 hectares está considerando plantar três culturas diferentes,
milho, soja e aveia. O fazendeiro quer usar todos os 1200 hectares. A semente de milho custa
20 reais por hectare, enquanto as sementes de soja e aveia custam 50 reais e 12 reais por hectare, respectivamente.
O fazendeiro tem 40.000 reais disponíveis para comprar sementes e pretende gastar tudo.
(a) Use as informações acima para formular duas equações lineares com três
incógnitas e resolva.
(b) As soluções do sistema são escolhas que o fazendeiro pode fazer. Escreva duas soluções razoáveis.
(c) Suponha que no outono, quando as culturas amadurecem, o fazendeiro possa obter

Capítulo Um. Sistemas Lineares
receita de 100 reais por hectare para milho, 300 reais por hectare para soja e 80 reais por hectare
para aveia. Qual das suas duas soluções da parte anterior teria resultado em uma
receita maior?

## 2.24 Parametrize o conjunto solução deste sistema de uma equação.
x1 + x2 + · · · + xn = 0
2.25
(a) Aplique o Método de Gauss ao lado esquerdo para resolver
x + 2y
−w = a
2x
+ z
= b
x + y
+ 2w = c
para x, y, z e w, em termos das constantes a, b e c.
(b) Use sua resposta da parte anterior para resolver isto.
x + 2y
−w =
2x
+ z
=
x + y
+ 2w = −2

## 2.26 Por que a vírgula é necessária na notação ‘ai,j’ para entradas de matrizes?
2.27 Dê a matriz 4×4 cuja entrada i, j-ésima é
(a) i + j;
(b) −1 elevado à potência i + j.

## 2.28 Para qualquer matriz A, a transposta de A, escrita AT, é a matriz cujas colunas
são as linhas de A. Encontre a transposta de cada uma destas.
(a)
1

(b)
2
−3

(c)
 5

(d)




2.29
(a) Descreva todas as funções f(x) = ax2 +bx+c tais que f(1) = 2 e f(−1) = 6.
(b) Descreva todas as funções f(x) = ax2 + bx + c tais que f(1) = 2.

## 2.30 Mostre que qualquer conjunto de cinco pontos do plano R2 está sobre uma seção cônica comum,
isto é, todos satisfazem alguma equação da forma ax2 + by2 + cxy + dx + ey + f = 0
onde alguns de a, . . . , f são não nulos.

## 2.31 Crie um sistema de quatro equações/quatro incógnitas tendo
(a) um conjunto solução com um parâmetro;
(b) um conjunto solução com dois parâmetros;
(c) um conjunto solução com três parâmetros.
? 2.32 [Shepelev] Este quebra-cabeça é de um site russo http://www.arbuz.uz/ e
há muitas soluções para ele, mas a minha usa álgebra linear e é muito ingênua.
Há um planeta habitado por arbuzoides (melancieiros, traduzindo do russo).
Essas criaturas são encontradas em três cores: vermelho, verde e azul. Há 13 arbuzoides vermelhos, 15 azuis e 17 verdes. Quando dois arbuzoides de cores diferentes
se encontram, ambos mudam para a terceira cor.
A pergunta é: pode acontecer algum dia que todos eles assumam a mesma cor?
? 2.33 [Olimpíada da URSS no. 174]
(a) Resolva o sistema de equações.
ax +
y = a2
x + ay =
Para quais valores de a o sistema deixa de ter soluções, e para quais valores
de a há infinitas soluções?
