> Conteúdo adaptado de [Algebrica](https://algebrica.org/inequalities-with-absolute-value/), CC BY-NC 4.0

# Inequações com valor absoluto

Técnica

A estrutura do verbete é apresentada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Fácil

4

Requer

0

Habilita

Os conceitos a seguir, [Valor absoluto](https://algebrica.org/absolute-value/), [Inequações lineares](https://algebrica.org/linear-inequalities/), [Propriedades dos números reais](https://algebrica.org/properties-of-real-numbers/), [Sistemas de inequações](https://algebrica.org/systems-of-inequalities/), são exigidos como pré-requisitos para este verbete.

## Introdução

O [valor absoluto](<../absolute-value/>) de um número real \(x\) é definido da seguinte forma:

\[|x| = \begin{cases} +x & \text{se } x \geq 0 \\\\[6pt] -x & \text{se } x < 0 \end{cases} \, \forall \, x \in \mathbb{R} \]

Geometricamente, \(|x|\) representa a distância de \(x\) até a origem na reta real e, de modo mais geral, \(|x - a|\) representa a distância entre \(x\) e o ponto \(a\). Essa interpretação geométrica costuma ser a maneira mais natural de compreender inequações envolvendo valor absoluto, e ela orientará a intuição por trás dos métodos de resolução discutidos a seguir.


As propriedades que fundamentam a resolução de tais inequações são as seguintes. Para todo [número real](<../properties-of-real-numbers/>) \(k > 0\) e toda expressão real \(f(x)\), valem as equivalências:

  * \( |f(x)| \leq k \quad \) se \( -k \leq f(x) \leq k.\)

  * \(|f(x)| \geq k \quad \) se \(f(x) \leq -k \, \) ou \( \, f(x) \geq k.\)


As mesmas equivalências se estendem naturalmente aos casos de desigualdade estrita, substituindo \(\leq\) por \(<\) e \(\geq\) por \(>\). Quando \(k = 0\), a inequação \(|f(x)| \leq 0\) é satisfeita apenas quando \(f(x) = 0\), pois o valor absoluto é sempre não negativo. Para \(k < 0\), a inequação \(|f(x)| \leq k\) não tem solução para nenhum \(x\).

Um método alternativo, aplicável sempre que a expressão dentro do valor absoluto for [linear](<../linear-inequalities/>), consiste em analisar o sinal do argumento por meio de sua definição por partes. Identifica-se o ponto em que o argumento se anula, divide-se a reta real nas duas semirretas correspondentes e reescreve-se a inequação separadamente em cada uma delas, removendo o valor absoluto. As soluções parciais são então reunidas por união.

###### Resolver uma inequação envolvendo valor absoluto segue o mesmo princípio de resolver uma [equação com valor absoluto](<../absolute-value-equations/>): aplicam-se as propriedades que definem a função valor absoluto para removê-lo algebricamente, reduzindo o problema a um conjunto de inequações comuns a serem resolvidas e combinadas.

## A desigualdade triangular

Um resultado fundamental intimamente relacionado às inequações com valor absoluto é a desigualdade triangular. Para quaisquer dois números reais \(a\) e \(b\), vale a seguinte relação:

\[|a + b| \leq |a| + |b| \]

Essa desigualdade afirma que o valor absoluto de uma soma nunca excede a soma dos valores absolutos. Sua demonstração e uma discussão detalhada de suas consequências são apresentadas no verbete sobre [valor absoluto](<../absolute-value/>).

###### Vale a pena ter esse resultado em mente ao trabalhar com expressões envolvendo somas de valores absolutos, pois ele fornece uma cota superior imediata que pode simplificar estimativas sem exigir uma análise completa caso a caso.

## Exemplo 1

Considere a seguinte inequação simples:

\[|x - 3| \leq 5 \]

Aplicando a propriedade fundamental para o caso \(\leq\), obtém-se um [sistema](<../systems-of-inequalities/>) de duas inequações simultâneas:

\[-5 \leq x - 3 \leq 5 \]

Para isolar \(x\), soma-se 3 a todos os três membros da inequação composta. Essa operação é admissível porque somar a mesma quantidade a ambos os lados de uma inequação não altera seu sentido.

\[-5 + 3 \leq x \leq 5 + 3 \]

\[-2 \leq x \leq 8 \]

Representando os valores obtidos na reta real, obtém-se a seguinte figura:

| \[-2\]| \[8\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
A linha destacada representa a interseção das duas condições: a solução é o conjunto de valores de \(x\) para os quais ambas as inequações são satisfeitas simultaneamente. A solução é, portanto, o intervalo fechado \([-2,\, 8]\).

A solução é, portanto, o intervalo fechado \([-2,\, 8]\).

## Exemplo 2

Considere a seguinte inequação:

\[|2x + 1| > 3 \]

Aplicando a propriedade fundamental para o caso \(>\), a inequação se divide em duas condições alternativas, cada uma das quais deve ser satisfeita independentemente.

\[2x + 1 < -3 \] \[2x + 1 > 3\]

Resolvendo a primeira condição, subtraindo 1 de ambos os lados, obtém-se \(2x < -4\), e dividindo por 2, obtém-se \(x < -2\). Como o divisor é positivo, o sentido da inequação é preservado.

Resolvendo a segunda condição da mesma forma e subtraindo 1, obtém-se \(2x > 2\), e dividindo por 2, obtém-se \(x > 1\).

Representando os valores obtidos na reta real, obtém-se a seguinte figura:

| \[-2\]| \[1\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
Como no caso visto anteriormente, a linha destacada representa a união das duas condições: a solução é o conjunto de valores de \(x\) para os quais pelo menos uma das duas inequações é satisfeita.

A solução é, portanto, a união dos intervalos abertos \((-\infty,\, -2) \cup (1,\, +\infty)\).

## Exemplo 3

Considere a seguinte inequação, na qual aparecem dois valores absolutos distintos:

\[|x + 1| + |x - 2| > 4 \]

Quando uma inequação contém mais de um valor absoluto, a abordagem mais sistemática é particionar a reta real de acordo com os zeros dos argumentos. As expressões \(x + 1\) e \(x - 2\) se anulam em \(x = -1\) e \(x = 2\), respectivamente, o que dá três regiões a serem analisadas separadamente.


Caso \(x < -1\). Nessa região, \(x + 1 < 0\) e \(x - 2 < 0\), logo ambos os argumentos são negativos e o valor absoluto inverte seus sinais. A inequação se torna a seguinte:

\[-(x + 1) + (-(x - 2)) > 4 \]

\[-x - 1 - x + 2 > 4 \]

\[-2x + 1 > 4 \]

Subtraindo 1 de ambos os lados, obtém-se \(-2x > 3\). Dividindo por \(-2\) e invertendo o sentido da inequação, já que o divisor é negativo, obtém-se o seguinte:

\[x < -\frac{3}{2} \]

Essa condição deve valer dentro da região \(x < -1\). Como \(-\frac{3}{2} < -1\), a condição \(x < -\frac{3}{2}\) é a mais restritiva das duas, e a interseção com \(x < -1\) se reduz a \(x < -\frac{3}{2}\). A contribuição desse caso é, portanto, \(\left(-\infty,\, -\frac{3}{2}\right)\).


Caso \(-1 \leq x < 2\). Nessa região, \(x + 1 \geq 0\) e \(x - 2 < 0\). A inequação se torna a seguinte:

\[(x + 1) + (-(x - 2)) > 4 \]

\[x + 1 - x + 2 > 4 \]

\[3 > 4 \]

Trata-se de uma contradição, que não vale para nenhum valor de \(x\). O Caso II, portanto, não produz solução.


Caso \(x \geq 2\). Nessa região, \(x + 1 > 0\) e \(x - 2 \geq 0\), logo ambos os argumentos são não negativos e o valor absoluto os deixa inalterados. A inequação se torna a seguinte:

\[(x + 1) + (x - 2) > 4 \]

\[2x - 1 > 4 \]

Somando 1 a ambos os lados, obtém-se \(2x > 5\), e dividindo por 2, obtém-se o seguinte:

\[x > \frac{5}{2} \]

Fazendo a interseção com \(x \geq 2\): como \(\frac{5}{2} > 2\), a condição efetiva é \(x > \frac{5}{2}\). A contribuição desse caso é, portanto, \(\left(\frac{5}{2},\, +\infty\right)\).


Reunindo as contribuições dos três casos, as soluções parciais obtidas em cada região da reta real são representadas a seguir.

| \[-\frac{3}{2}\]| \[\frac{5}{2}\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
A união das duas semirretas abertas dá o conjunto solução completo.

A solução da inequação é, portanto:

\[\left(-\infty,\, -\frac{3}{2}\right) \cup \left(\frac{5}{2},\, +\infty\right) \]

## Exemplo 4

Consideramos agora um caso mais elaborado, no qual o lado direito da inequação não é um número fixo, mas um [parâmetro real](<../equations-with-parameters/>) \(k\). A estrutura do conjunto solução depende do valor de \(k\), e uma discussão completa exige tratar vários casos separadamente. Considere a seguinte inequação:

\[|x - 1| > k \]

O comportamento da solução muda substancialmente conforme \(k\) seja negativo, nulo ou positivo, e é isso que nos propomos a determinar.


Caso \(k < 0\). Como o valor absoluto é sempre não negativo, o lado esquerdo satisfaz \(|x - 1| \geq 0 > k\) para todo \(x\) real. A inequação é, portanto, satisfeita por todos os números reais, e a solução é \(\mathbb{R}\).


Caso \(k = 0\). A inequação se reduz a \(|x - 1| > 0\), que vale para todo \(x\), exceto o ponto em que o valor absoluto se anula. Como \(|x - 1| = 0\) se e somente se \(x = 1\), a solução é \(\mathbb{R} \setminus {1}\).


Caso \(k > 0\). Aplicando a propriedade fundamental para o caso \(>\), a inequação se divide em duas condições alternativas:

\[x - 1 < -k \] \[x - 1 > k\]

Somando 1 a ambos os lados de cada condição, obtém-se o seguinte:

\[x < 1 - k \qquad \text{ou} \qquad x > 1 + k \]


Representando a solução na reta real, obtém-se a seguinte figura:

| \[1-k\]| \[1+k\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
Observe que, quando \(k \to 0^+\), os dois pontos de fronteira \(1 - k\) e \(1 + k\) se aproximam de 1 por lados opostos, e o conjunto solução se aproxima de \(\mathbb{R} \setminus \\{1\\}\), de modo consistente com o caso \(k = 0\).

A solução é, portanto, a união de dois intervalos abertos: \[\left(-\infty,\, 1-k\right) \cup \left(1+k,\, +\infty\right)\]

## Inequações com lado direito não constante

As equivalências enunciadas acima pressupõem que o lado direito seja uma constante positiva \(k\). Quando o lado direito é ele próprio uma função de \(x\), digamos \(g(x)\), a situação exige cuidado adicional. Considere a seguinte inequação.

\[|f(x)| \leq g(x) \]

Aplicando o mesmo raciocínio de antes, isso é equivalente à seguinte inequação composta.

\[-g(x) \leq f(x) \leq g(x) \]

No entanto, essa redução só é válida quando \(g(x) > 0\). Se \(g(x) \leq 0\) em algum ponto, a inequação \(|f(x)| \leq g(x)\) não pode ser satisfeita ali, pois o lado esquerdo é sempre não negativo. A abordagem correta é, portanto, impor \(g(x) > 0\) como condição necessária e fazer sua interseção com a solução da inequação composta. Como exemplo concreto, considere o seguinte.

\[|x - 1| \leq 2x - 3 \]

O lado direito \(g(x) = 2x - 3\) é positivo apenas quando \(x > \frac{3}{2}\). Fora dessa região, a inequação não tem solução, independentemente do valor de \(|x - 1|\). Dentro da região \(x > \frac{3}{2}\), a inequação é equivalente ao seguinte sistema.

\[-(2x - 3) \leq x - 1 \leq 2x - 3 \]

A inequação da esquerda \(-(2x - 3) \leq x - 1\) se simplifica para \(-2x + 3 \leq x - 1\), isto é, \(4 \leq 3x\), o que dá \(x \geq \frac{4}{3}\). A inequação da direita \(x - 1 \leq 2x - 3\) se simplifica para \(2 \leq x\), o que dá \(x \geq 2\). Como \(\frac{4}{3} < \frac{3}{2} < 2\), a condição \(x \geq \frac{4}{3}\) já está implicada pela exigência \(x > \frac{3}{2}\), e a restrição determinante entre as três é \(x \geq 2\). Representando a solução na reta real, obtém-se a seguinte figura.

| \[\frac{4}{3}\]| \[\frac{3}{2}\]| \[2\]|   
---|---|---|---|---  
| | | |   
| | | |   
| | | |   
| | | |   
| | | |   
  
Os três valores críticos que aparecem no gráfico refletem as três condições independentes obtidas durante a resolução: o limiar \(\frac{4}{3}\) proveniente da inequação da esquerda, o limiar \(\frac{3}{2}\) proveniente da exigência de positividade de \(g(x)\), e o limiar 2 proveniente da inequação da direita. Como cada condição é mais restritiva que a anterior, a solução efetiva é determinada inteiramente pelo limite mais à direita.

A solução é, portanto, o intervalo \([2, +\infty)\).
