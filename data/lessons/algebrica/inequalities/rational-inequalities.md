> Conteúdo adaptado de [Algebrica](https://algebrica.org/rational-inequalities/), CC BY-NC 4.0

# Inequações racionais

## Introdução

Uma inequação racional é uma inequação que envolve pelo menos uma expressão racional, isto é, uma razão em que tanto o numerador quanto o denominador são [polinômios](<../polynomials>). O domínio natural de tal expressão é o conjunto de todos os números reais para os quais o denominador não se anula; qualquer valor de \(x\) que torne o denominador igual a zero é excluído do domínio e não pode pertencer ao conjunto solução. Toda inequação racional pode ser reduzida a uma das seguintes formas canônicas.

\[\frac{P(x)}{Q(x)} > 0 \qquad \frac{P(x)}{Q(x)} \geq 0\] \[\frac{P(x)}{Q(x)} < 0 \qquad \frac{P(x)}{Q(x)} \leq 0\]

Em cada caso, \(P(x)\) e \(Q(x)\) são polinômios com coeficientes reais, e a expressão do lado esquerdo está definida apenas onde \(Q(x) \neq 0\). Essas inequações recebem esse nome a partir da noção de função racional, da mesma forma que as [equações racionais](<../rational-equations>). Todas as quatro formas são resolvidas pelo mesmo método, como ilustrado nos exemplos a seguir.


Resolver uma inequação racional significa encontrar todos os valores de \(x\) no domínio natural da expressão para os quais a inequação é verdadeira. A abordagem padrão segue os passos a seguir.

  * O primeiro passo é reescrever a inequação de modo que todos os termos apareçam no lado esquerdo e o lado direito seja zero, reduzindo assim o problema a uma das formas canônicas acima. Isso permite estudar o sinal de uma única expressão racional em vez de comparar duas expressões separadas.
  * O segundo passo é determinar o [domínio](<../determining-the-domain-of-a-function/>) natural da expressão racional, identificando todos os valores de \(x\) para os quais o denominador se anula. Esses valores devem ser excluídos do conjunto solução, independentemente do símbolo da inequação.
  * O terceiro passo é encontrar os zeros do numerador e os zeros do denominador separadamente. Esses pontos críticos, tomados em conjunto, dividem a reta real em intervalos abertos nos quais a expressão racional mantém sinal constante, pois o sinal de uma razão só pode mudar onde o numerador ou o denominador se anula.
  * O quarto passo é construir um [quadro de sinais](<../sign-analysis-in-inequalities/>), registrando o sinal do numerador e o sinal do denominador em cada intervalo, e então determinar o sinal da razão pela regra padrão: a razão é positiva quando numerador e denominador têm o mesmo sinal, e negativa quando têm sinais opostos.
  * O quinto passo é reunir os intervalos em que o sinal da expressão é compatível com a inequação original, tomando o cuidado de incluir os zeros do numerador se e somente se a inequação for não estrita, e de excluir em todos os casos os zeros do denominador.


##### A observação fundamental que sustenta esse método é que uma expressão racional \(P(x)/Q(x)\) só pode mudar de sinal em um zero de \(P(x)\) ou em um zero de \(Q(x)\). Entre dois pontos críticos consecutivos quaisquer, a expressão é estritamente positiva ou estritamente negativa em todo o intervalo, o que torna suficiente testar um único valor representativo em cada intervalo.

## Multiplicidade e mudanças de sinal

A multiplicidade de cada zero é crucial para determinar como o sinal de uma expressão racional muda ao atravessar seus pontos críticos. Um zero de multiplicidade ímpar, esteja ele no numerador ou no denominador, faz a expressão mudar de sinal quando \(x\) atravessa esse ponto. A expressão é positiva de um lado e negativa do outro.

Em contrapartida, um zero de multiplicidade par não produz mudança de sinal. A expressão mantém o mesmo sinal em ambos os lados desse ponto, porque o fator correspondente contribui com uma potência par, que não muda de sinal em uma vizinhança do zero.

Esse comportamento deve ser considerado explicitamente ao construir o quadro de sinais. Tratar todos os pontos críticos como pontos de mudança de sinal, independentemente da multiplicidade, é um erro comum que produz conjuntos solução incorretos quando fatores repetidos aparecem no numerador ou no denominador.


Considere a seguinte inequação, que demonstra o efeito da multiplicidade par no quadro de sinais.

\[\frac{(x-1)^2}{x-3} \geq 0\]

O denominador se anula em \(x = 3\), que deve, portanto, ser excluído do conjunto solução independentemente do símbolo da inequação, pois a expressão é indefinida nesse ponto. O domínio natural é, assim, o conjunto de todos os números reais com \(x \neq 3\). O numerador se anula em \(x = 1\), que é um zero de multiplicidade dois. Os pontos críticos são \(x = 1\) e \(x = 3\), e eles dividem a reta real em três intervalos.

| | \[1\]| \[3\]  
---|---|---|---  
\[(x-1)^2 \geq 0\]| \(\boldsymbol{+}\)| \(\boldsymbol{+}\)| \(\boldsymbol{+}\)  
\[x - 3 \geq 0\]| \(\boldsymbol{-}\)| \(\boldsymbol{-}\)| \(\boldsymbol{+}\)  
\[\frac{(x-1)^2}{x-3} \geq 0\]| \(\boldsymbol{-}\)| \(\boldsymbol{-}\)| \(\boldsymbol{+}\)  
  
Como \((x-1)^2\) é não negativo para todo \(x\) real e é igual a zero apenas em \(x = 1\), ele não muda de sinal quando \(x\) atravessa \(x = 1\). O sinal de toda a expressão é, portanto, determinado unicamente pelo sinal do denominador \(x - 3\).

A expressão é não negativa quando \(x > 3\), e é igual a zero em \(x = 1\). O ponto \(x = 3\) é excluído do conjunto solução porque não pertence ao domínio natural da expressão. O conjunto solução é o seguinte.

\[\\{1\\} \cup (3, +\infty)\]

O ponto \(x = 1\) aparece como um ponto isolado no conjunto solução, uma consequência da multiplicidade par do zero correspondente.

## Estrutura do conjunto solução

O conjunto solução de uma inequação racional é sempre uma união de intervalos da reta real, possivelmente complementada por pontos isolados. Cada intervalo do conjunto solução é limitado por pontos críticos, e suas extremidades são zeros do numerador, que podem ser incluídos se a inequação for não estrita, ou zeros do denominador, que são sempre excluídos. Quando um zero de multiplicidade par aparece no numerador, ele contribui com um ponto isolado para o conjunto solução, em vez de um intervalo, como discutido na seção anterior sobre multiplicidade e mudanças de sinal.

Para tornar isso concreto, considere uma expressão racional com pontos críticos em \(x = 1\), \(x = 2\) e \(x = 4\), em que \(x = 2\) é um zero do denominador. Se o quadro de sinais mostra que a expressão é não negativa em \([1, 2)\) e em \((2, 4]\), o conjunto solução é o seguinte.

\[[1, 2) \;\cup\; (2, 4]\]

O ponto \(x = 2\) está ausente de ambos os intervalos porque não pertence ao domínio natural da expressão, ainda que os intervalos adjacentes se estendam até ele por ambos os lados.

## Exemplo 1

Determine os valores de \(x\) que satisfazem a seguinte inequação.

\[\frac{x - 1}{2 - x} < 0 \]

A inequação já está na forma canônica. O denominador \(2 - x\) se anula em \(x = 2\), então esse valor deve ser excluído do conjunto solução. O domínio natural da expressão é o seguinte.

\[D = \lbrace x \in \mathbb{R} : x \neq 2 \rbrace \]

Para determinar os intervalos em que a inequação é satisfeita, usamos o fato de que uma expressão racional é negativa exatamente quando o numerador e o denominador têm sinais opostos. O numerador \(x - 1\) é negativo quando \(x < 1\), enquanto o denominador \(2 - x\) é negativo quando \(x > 2\). Construindo o [quadro de sinais](<../sign-analysis-in-inequalities/>), obtemos:

| | \[1\]| \[2\]  
---|---|---|---  
\[x - 1 \lt 0 \]| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)  
\[2 - x \lt 0 \]| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)  
\[\frac{x-1}{2-x} \lt 0 \]| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)  
  
Pelo quadro de sinais, a expressão é negativa nos intervalos \(x < 1\) e \(x > 2\). Como a inequação é estrita, as extremidades são excluídas, e o conjunto solução é o seguinte:

\[(-\infty,\, 1) \;\cup\; (2,\, +\infty) \]

## Exemplo 2

Determine os valores de \(x\) que satisfazem a seguinte inequação.

\[\frac{x - 1}{x^2 - 5x + 6} \geq 0 \]

O denominador é um polinômio do 2º grau cujos zeros são encontrados resolvendo a [equação do 2º grau](<../quadratic-equations/>) associada. O polinômio [se fatora](<../factoring-quadratic-equations/>) da seguinte forma.

\[(x-3)(x-2) = 0\]

Isso dá \(x = 2\) e \(x = 3\), que são os valores que anulam o denominador e devem, portanto, ser excluídos do conjunto solução. O domínio natural é o seguinte.

\[D = \lbrace \, x \in \mathbb{R} : x \neq 2, \, x \neq 3 \,\rbrace \]

O numerador se anula em \(x = 1\), o que, junto com \(x = 2\) e \(x = 3\), dá três pontos críticos que dividem a reta real em quatro intervalos abertos. Representamos agora seus sinais em um [quadro de sinais](<../sign-analysis-in-inequalities/>):

| | \[1 \]| \[2 \]| \[3 \]  
---|---|---|---|---  
\[x-1 \geq 0 \]| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)  
\[x^2 - 5x + 6 \geq 0 \]| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\[\frac{x - 1}{x^2 - 5x + 6} \geq 0\]| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
  
Pelo quadro de sinais, a expressão é não negativa no intervalo \(1 \leq x < 2\) e no intervalo \(x > 3\). As extremidades \(x = 2\) e \(x = 3\) são excluídas porque não pertencem ao domínio natural, enquanto \(x = 1\) é incluído porque a inequação é não estrita e o numerador se anula nesse ponto.

O conjunto solução é o seguinte:

\[[1, 2) \;\cup\; (3, +\infty) \]

## Redução à forma canônica

O método descrito acima pressupõe que a inequação já está na forma canônica, com uma única expressão racional no lado esquerdo e zero no lado direito. Na prática, as inequações nem sempre aparecem nessa forma. Um caso comum é aquele em que uma expressão racional aparece em ambos os lados, como a seguinte.

\[\frac{2x + 1}{x - 3} \geq \frac{1}{x + 1}\]

A abordagem correta é mover todos os termos para o lado esquerdo e combiná-los em uma única expressão racional. Subtraindo o lado direito de ambos os lados, obtemos o seguinte.

\[\frac{2x + 1}{x - 3} - \frac{1}{x + 1} \geq 0\]

As duas frações são então combinadas sobre um denominador comum.

\[\frac{(2x + 1)(x + 1) - (x - 3)}{(x - 3)(x + 1)} \geq 0\]

Expandindo o numerador, obtemos o seguinte.

\[\frac{2x^2 + 3x + 1 - x + 3}{(x - 3)(x + 1)} \geq 0\]

que se simplifica para o seguinte.

\[\frac{2x^2 + 2x + 4}{(x - 3)(x + 1)} \geq 0\]

O numerador \(2x^2 + 2x + 4\) pode ser escrito como \(2(x^2 + x + 2)\). O discriminante de \(x^2 + x + 2\) é \(\Delta = 1 - 8 = -7 < 0\), então o polinômio do 2º grau [não tem raízes reais](<../quadratic-equations-with-complex-solutions/>) e é estritamente positivo para todo \(x\) real. O sinal de toda a expressão é, portanto, determinado unicamente pelo sinal do denominador \((x-3)(x+1)\), que é positivo quando \(x < -1\) ou \(x > 3\). Como o numerador nunca é zero, nenhuma das extremidades pode ser incluída, e o conjunto solução é o seguinte.

\[(-\infty, -1) \;\cup\; (3, +\infty) \]

Um erro comum nesse tipo de problema é multiplicar ambos os lados da inequação original por \(x - 3\) ou \(x + 1\) sem levar em conta o sinal desses fatores. Como o sinal de uma expressão linear depende de \(x\), tal multiplicação exigiria uma análise de casos e é mais sujeita a erros do que a redução à forma canônica ilustrada acima.

## Referências selecionadas

  * **University of Rhode Island, L. Barnes**. [Solving Polynomial and Rational Inequalities](https://www.math.uri.edu/~lbarnes/classes/2019-2020/spring/Inequality%20Lecture%20Notes.pdf)
  * **Florida State University, P. Kirby**. [Solving Polynomial and Rational Inequalities](https://www.math.fsu.edu/~pkirby/mac1140/5_4Inequalities.pdf)
  * **Stitz-Zeager Open Mathematics, C. Stitz, J. Zeager**. [Rational Inequalities and Applications](https://stitz-zeager.com/szprecalc08262010.pdf)
  * **Lamar University, P. Dawkins**. [Rational Inequalities](https://tutorial.math.lamar.edu/classes/alg/SolveRationalInequalities.aspx)
