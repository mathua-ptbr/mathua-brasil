# O Método da Divisão Sintética


## Introdução

A divisão sintética (ou regra de Ruffini) é um método para dividir um polinômio por um binômio da forma \((x - a)\). É amplamente utilizada para fatorar polinômios e simplificar a resolução de equações de grau superior a dois, especialmente quando estas não podem ser reduzidas a equações quadráticas, monômios ou trinômios padrão. Quando \(a\) é uma raiz de um polinômio \(P(x)\) de grau \(n\) e o binômio \((x - r)\) é um fator de \(P(x)\), podemos escrever:

\[
P(x) = (x - r)\ Q(x)
\]
onde \(Q(x)\) é um polinômio de grau \(n - 1\).

A divisão sintética é útil por dois motivos:

+ O método fornece uma maneira simples de dividir por \((x - r)\), tornando a fatoração de um polinômio quase imediata assim que uma raiz é identificada.

+ Como cada passo reduz o grau do polinômio, equações de grau mais alto se tornam mais fáceis de lidar, e outras raízes ou fatores frequentemente aparecem ao longo do caminho.

Embora esse método seja frequentemente usado em conjunto com o teorema das raízes racionais, ele não é a única técnica disponível. Dependendo de como a expressão é construída, outras ferramentas, como produtos notáveis ou métodos de fatoração como o método AC, às vezes podem levar à fatoração de forma mais fácil ou direta.


## Teorema das raízes racionais

O teorema das raízes racionais é usado para encontrar as raízes racionais de um polinômio com coeficientes inteiros, quando elas existem. Considere um polinômio da forma:

\[
P(x) = a_{n}x^{n} + a_{n-1}x^{n-1} + \dotsb + a_{1}x + a_{0}
\]

onde os coeficientes \(a_n, a_{n-1}, \dotsc, a_0 \in \mathbb{Z}\) e \(a_n \neq 0\). O teorema das raízes racionais afirma que, se \(P(x)\) admite uma raiz racional, então essa raiz pode sempre ser escrita como:

\[
r = \frac{p}{q}
\]

onde \(p\) e \(q\) são inteiros primos entre si, \(p\) é um divisor do termo constante \(a_0\) e \(q\) é um divisor do coeficiente líder \(a_n\). Tanto divisores positivos quanto negativos são admitidos, pois o sinal de \(r\) depende dos sinais de \(p\) e \(q\). Dessa forma, é possível reduzir a busca por soluções racionais a uma lista finita de candidatos possíveis, obtida combinando os divisores de \(a_0\) com os de \(a_n\).

> Dois inteiros são primos entre si quando seu máximo divisor comum é 1. Isso significa que eles não compartilham nenhum fator além de 1.


## Enunciado do método

Para ilustrar como o método funciona, considere um polinômio \(P(x)\) de grau \(n\) com coeficientes reais:

\[
P(x) = a_{n}x^{n} + a_{n-1}x^{n-1} + \dotsb + a_{1}x + a_{0}
\]

Dividindo \(P(x)\) por um binômio da forma \((x - r)\), com \(r\) real, o resultado pode ser escrito como:

\[
P(x) = (x - r)\ Q(x) + R
\]

\(Q(x)\), o quociente, é um polinômio de grau \(n - 1\). \(R\) é o resto (uma constante real) e, pelo teorema do resto, coincide com o valor de \(P\(r\)\). Além disso, se \(r\) é uma raiz de \(P(x)\), o resto é zero e \((x - r)\) se torna um fator do polinômio.

O procedimento como um todo é bastante mecânico e segue estes passos:

+ Escreva os coeficientes de \(P(x)\) começando pelo grau mais alto, e lembre-se de colocar um zero sempre que faltar uma potência de \(x\).
+ Coloque a raiz candidata \(r\) à esquerda da linha de coeficientes.
+ Abaixe o coeficiente líder \(a_n\) para a linha de baixo, onde ele se torna o coeficiente líder de \(Q(x)\).
+ Multiplique o valor recém-escrito na linha de baixo por \(r\), e some o resultado ao próximo coeficiente da linha de cima. Escreva a soma na linha de baixo.
+ Repita o passo anterior para cada coeficiente, avançando da esquerda para a direita.
+ O último valor da linha de baixo é o resto \(R\). Os valores anteriores são os coeficientes de \(Q(x)\), organizados em ordem decrescente de grau.

Após \(n\) iterações o procedimento termina, e você tem tanto o quociente quanto o resto. Se \(R = 0\), então \(P(x) = (x - r)\ Q(x)\), e você pode aplicar o mesmo procedimento a \(Q(x)\) para encontrar mais raízes.

> A divisão sintética é equivalente à divisão longa de polinômios por \((x - r)\), mas opera apenas sobre os coeficientes e evita reescrever a variável a cada passo. No entanto, a escolha de \(r\) não garante que se produza um fator: se \(R \neq 0\), então \(r\) não é uma raiz de \(P(x)\), e \((x - r)\) não é um fator do polinômio.


## Exemplo

Vamos examinar um exemplo concreto. Considere o polinômio:

\[
P(x) = x^3 - 6x^2 + 11x - 6
\]

Queremos identificar suas raízes racionais usando o teorema das raízes racionais. De acordo com o teorema, qualquer raiz racional deve ter a forma:

\[
r = \frac{p}{q}
\]

onde \(p\) divide o termo constante \(a_0 = -6\) e \(q\) divide o coeficiente líder \(a_3 = 1\). Como os únicos divisores de 1 são \(\pm 1\), o conjunto de raízes racionais possíveis é:

\[
r \in \{\, \pm 1,\ \pm 2,\ \pm 3,\ \pm 6 \,\}
\]

Para determinar qual desses candidatos é uma raiz de fato, calculamos \(P(x)\) em cada valor. Testando \(x = 1\):

\[
\begin{align}
P(1) &= 1^3 - 6 \cdot 1^2 + 11 \cdot 1 - 6 \\[6pt]
     &= 1 - 6 + 11 - 6 \\[6pt]
     &= 0
\end{align}
\]

Como \(P(1) = 0\), concluímos que \(x = 1\) é uma raiz do polinômio, e portanto podemos aplicar a divisão sintética para dividir \(P(x)\) por \((x - 1)\).

Começamos montando a tabela. Na linha de cima inserimos os coeficientes de \(P(x)\) em ordem decrescente de grau. Se faltasse o coeficiente de algum grau, escreveríamos 0 em seu lugar. À esquerda colocamos o valor da raiz, que é 1. A linha de baixo está inicialmente vazia e será preenchida durante o procedimento.

\[
\begin{array}{c|cccc}
  & 1 & -6 & 11 & -6 \\[4pt]
1 &   &    &    &    \\[4pt]
\hline
  &   &    &    &
\end{array}
\]

Abaixamos o coeficiente líder sem alterá-lo, colocando-o como a primeira entrada da linha de baixo.

\[
\begin{array}{c|cccc}
  & 1 & -6 & 11 & -6 \\[4pt]
1 &   &    &    &    \\[4pt]
\hline
  & 1 &    &    &
\end{array}
\]

Multiplicamos a raiz pelo valor recém-escrito na linha de baixo, e colocamos o produto na linha do meio, acima do próximo coeficiente.

\[
\begin{array}{c|cccc}
  & 1 & -6 & 11 & -6 \\[4pt]
1 &   &  1 &    &    \\[4pt]
\hline
  & 1 &    &    &
\end{array}
\]

Somamos o coeficiente da linha de cima com o produto da linha do meio, e escrevemos o resultado na linha de baixo.

\[
\begin{array}{c|cccc}
  & 1 & -6 & 11 & -6 \\[4pt]
1 &   &  1 &    &    \\[4pt]
\hline
  & 1 & -5 &    &
\end{array}
\]

Multiplicamos a raiz pelo novo valor da linha de baixo, e colocamos o produto acima do próximo coeficiente.

\[
\begin{array}{c|cccc}
  & 1 & -6 & 11 & -6 \\[4pt]
1 &   &  1 & -5 &    \\[4pt]
\hline
  & 1 & -5 &    &
\end{array}
\]

Somamos o coeficiente com o produto, e escrevemos o resultado na linha de baixo.

\[
\begin{array}{c|cccc}
  & 1 & -6 & 11 & -6 \\[4pt]
1 &   &  1 & -5 &    \\[4pt]
\hline
  & 1 & -5 &  6 &
\end{array}
\]

Repetimos a multiplicação para a última coluna.

\[
\begin{array}{c|cccc}
  & 1 & -6 & 11 & -6 \\[4pt]
1 &   &  1 & -5 &  6 \\[4pt]
\hline
  & 1 & -5 &  6 &
\end{array}
\]

Por fim, somamos o último coeficiente com o produto para obter o resto.

\[
\begin{array}{c|cccc}
  & 1 & -6 & 11 & -6 \\[4pt]
1 &   &  1 & -5 &  6 \\[4pt]
\hline
  & 1 & -5 &  6 &  0
\end{array}
\]

A última entrada da linha de baixo é o resto da divisão, e neste caso é zero. Isso confirma que \(x = 1\) é uma raiz de \(P(x)\) e que \((x - 1)\) é um fator do polinômio. As entradas anteriores da linha de baixo são os coeficientes do quociente \(Q(x)\), organizados em ordem decrescente de grau. Como o polinômio original tem grau três, o quociente tem grau dois, e obtemos:

\[
Q(x) = x^2 - 5x + 6
\]

O polinômio pode, portanto, ser escrito como:

\[
P(x) = (x - 1)(x^2 - 5x + 6)
\]

O fator quadrático pode ser decomposto ainda mais por técnicas elementares. Os dois números cujo produto é 6 e cuja soma é \(-5\) são \(-2\) e \(-3\), então podemos escrever:

\[
x^2 - 5x + 6 = (x - 2)(x - 3)
\]

Substituindo essa fatoração na expressão anterior, o polinômio \(P(x)\) admite a fatoração completa \(P(x) = (x - 1)(x - 2)(x - 3)\), e suas três raízes são 1, 2 e 3.

> Se o resto não for zero, o valor testado não é uma raiz do polinômio. Nesse caso, o procedimento deve ser repetido com um candidato diferente da lista fornecida pelo teorema das raízes racionais.


## Limitações

Em sua forma usual, o método se aplica a polinômios com coeficientes reais e divisores lineares da forma \((x - r)\) onde \(r \in \mathbb{R}\). Ele também tem algumas limitações.

A primeira é que, se o divisor tiver a forma \(x - (a + bi)\), o método não pode ser aplicado diretamente, porque o procedimento lida apenas com números reais e não com números complexos.

A segunda limitação é que dividir por \((x - r)\) fornece apenas um quociente e um resto. Portanto, para fatorar completamente um polinômio de grau \(n\), é preciso repetir o processo várias vezes.

Avançar pelas iterações exige conhecer uma raiz válida, o que torna a busca pelas raízes impraticável para polinômios de grau elevado.

> O teorema das raízes racionais facilita a busca para polinômios com coeficientes inteiros, porque a reduz a um número finito de candidatos. Mas ele não ajuda quando as raízes restantes são irracionais ou complexas.

## Um caso prático em que o método não pode ser aplicado

Suponha que queiramos dividir o polinômio \(P(x)\) pelo binômio \(D(x)\):

\[
P(x) = x^3 - 3x^2 + 4x - 4
\]
\[
D(x) = x - (1 + i)
\]

Como mencionado anteriormente, a divisão sintética só funciona com polinômios que têm coeficientes reais e divisores da forma \(x - r\) com \(r \in \mathbb{R}\). Neste exemplo o divisor tem a forma \(x - r\), mas o valor \(r = 1 + i\) é um número complexo e não um número real, e pelo motivo explicado acima a tabela de divisão sintética não pode ser usada para realizar a divisão.

Considere agora o caso em que \(1 + i\) é uma raiz do polinômio; calculando \(P(x)\) nesse valor, obtemos:

\[
\begin{align}
P(1 + i) &= (1 + i)^3 - 3(1 + i)^2 + 4(1 + i) - 4 \\[6pt]
&= (-2 + 2i) - 6i + (4 + 4i) - 4 \\[6pt]
&= -2
\end{align}
\]

O resultado não nulo demonstra que \(1 + i\) não é uma raiz de \(P(x)\). Embora a divisão por \(x - (1 + i)\) seja uma operação válida, a divisão sintética padrão não é aplicável. Em vez disso, deve-se usar a divisão longa de polinômios, pois é um método geral que não impõe restrições ao tipo de coeficientes.

> As raízes de \(P(x) = x^3 - 3x^2 + 4x - 4\) são a raiz real \(x = 2\) e o par conjugado complexo \(x = \frac{1 \pm i\sqrt{7}}{2}\). A raiz real pode ser identificada por inspeção ou aplicando o teorema das raízes racionais. As duas raízes restantes são obtidas a partir do fator quadrático que resulta após realizar a divisão sintética com a raiz real.


## Perspectiva computacional

Por que a divisão sintética é tão útil na prática? Tudo se resume a como ela se compara com as alternativas em termos de custo.

A divisão sintética consiste em uma sequência de operações, cada uma exigindo uma quantidade constante de trabalho, e por esse motivo sua complexidade é linear, \(O(n)\), onde \(n\) é o grau do polinômio. O custo aumenta proporcionalmente ao número de coeficientes, tornando a divisão por \((x - r)\) eficiente mesmo para polinômios de grau elevado.

A divisão longa de polinômios tem complexidade maior, \(O(n^2)\). A cada passo você multiplica e subtrai polinômios de grau decrescente, e o esforço total cresce quadraticamente. A divisão longa funciona com qualquer tipo de divisor, mas quando o divisor é linear, como \((x - r)\), a divisão sintética fornece o mesmo resultado a um custo muito menor.

A fatoração de polinômios é mais difícil. Para polinômios com coeficientes inteiros, nenhum algoritmo de tempo polinomial é conhecido atualmente, e na prática o processo combina várias técnicas, como testar raízes candidatas. Nesse caso, a divisão sintética desempenha um papel fundamental: uma vez encontrada uma raiz, ela remove o fator correspondente e deixa um polinômio mais simples.

As expressões \(O(n)\) e \(O(n^2)\) usam a notação Big-O, a maneira padrão de descrever como o número de operações de um algoritmo cresce com o tamanho da entrada.
