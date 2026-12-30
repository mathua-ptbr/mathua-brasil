# Integrais Impróprias


## Definição

Integrais impróprias são integrais nas quais ou o intervalo de integração é ilimitado, ou o integrando se torna ilimitado em um ou mais pontos, ou ambos. No cálculo elementar, a integral definida:

\[
\int_a^b f(x)\,dx
\]

é definida sob a suposição de que:

+ O intervalo \([a,b]\) é limitado.
+ A função \(f\) é contínua ou pelo menos integrável nesse intervalo.

No entanto, muitos problemas vão além dessas restrições. Podemos encontrar um intervalo ilimitado, como \((a,+\infty)\), ou uma função que se torna ilimitada em um ou mais pontos do intervalo. Nesses casos, a integral é chamada de integral imprópria. Seu significado não é imediato e deve ser definido por meio de um processo de limite.

> As integrais impróprias não ampliam a classe das funções integráveis à Riemann. Elas reinterpretam situações problemáticas por meio de limites de integrais ordinárias. A convergência é uma propriedade global: depende de como a função se comporta próximo ao infinito ou próximo a uma singularidade, não apenas localmente.


A necessidade de um processo de limite fica clara quando se tenta aplicar o Teorema Fundamental do Cálculo diretamente à seguinte integral:

\[
\int_{-1}^{1} \frac{1}{x^2}\,dx
\]

Um cálculo direto fornece \(\left[-x^{-1}\right]_{-1}^{1} = -2\), o que é claramente errado. O integrando é estritamente positivo, então a integral não pode ser negativa. O problema é que \(1/x^2\) tem uma singularidade em \(x=0\), que está dentro do intervalo (o Teorema Fundamental não se aplica aqui). Este exemplo mostra que estender a integração além de seu domínio clássico exige mais do que um cálculo mecânico: exige uma definição construída sobre limites.

> Aplicar cegamente o Teorema Fundamental do Cálculo a uma integral imprópria pode produzir resultados matematicamente sem sentido, não apenas imprecisos.

## Integrais impróprias em intervalos ilimitados

Suponha que \(f\) seja contínua em \([a,+\infty)\). A integral:

\[
\int_a^{+\infty} f(x)\,dx
\]

é definida como o limite:

\[
\int_a^{+\infty} f(x)\,dx
\;:=\;
\lim_{b \to +\infty} \int_a^b f(x)\,dx
\]

desde que esse limite exista e seja finito. Em outras palavras, integramos até um limite superior finito \(b\) e depois deixamos \(b\) crescer sem limite.

![Img. 1](svg/improper-integrals-1.svg)


+ Se o limite existe e é finito, diz-se que a integral converge: a área sob a curva acumula-se até um valor bem definido, apesar do domínio ilimitado.
+ Se o limite não existe ou é infinito, a integral diverge: nenhum valor finito pode ser atribuído a ela.


A mesma ideia se aplica quando o limite inferior é \(-\infty\). Para uma integral da forma:
\[
\int_{-\infty}^b f(x)\,dx
\]
a definição é simétrica:
\[
\int_{-\infty}^b f(x)\,dx
\;:=\;
\lim_{a \to -\infty} \int_a^b f(x)\,dx
\]

Para integrais sobre toda a reta real, nenhum dos extremos é finito, então um único limite não é mais suficiente. Em vez disso, dividimos a integral em um ponto arbitrário \(c\) e tratamos cada metade separadamente:
\[
\int_{-\infty}^{+\infty} f(x)\,dx
\]
é definida como:
\[
\begin{aligned}
\int_{-\infty}^{+\infty} f(x)\,dx &= \int_{-\infty}^c f(x)\,dx \\
&+ \int_c^{+\infty} \! f(x)\,dx
\end{aligned}
\]
para algum \(c\) real, desde que ambas as integrais convirjam separadamente. O resultado não depende da escolha de \(c\).

## Exemplo 1

Para ilustrar a convergência, calculamos a seguinte integral:
\[
\int_1^{+\infty} \frac{1}{x^2}\,dx
\]

Seguindo a definição, substituímos o limite superior infinito por um limite finito \(b\) e calculamos a integral ordinária resultante:

\[
\begin{aligned}
\int_1^b \frac{1}{x^2}\,dx &= \int_1^b x^{-2}\,dx \\
&= \left[ -x^{-1} \right]_1^b \\
&= -\frac{1}{b} + 1
\end{aligned}
\]

Resta tomar o limite quando \(b \to +\infty\). À medida que \(b\) cresce sem limite, o termo \(\frac{1}{b}\) se anula, e obtemos:

\[
\lim_{b \to +\infty} \left(1 - \frac{1}{b}\right) =1
\]

O limite existe e é finito, então concluímos:
\[
\int_1^{+\infty} \frac{1}{x^2}\,dx = 1
\]
e a integral converge para 1.

## Exemplo 2

Consideramos agora um caso em que o limite não é finito. A integral:

\[
\int_1^{+\infty} \frac{1}{x}\,dx
\]

parece estruturalmente semelhante à anterior, mas o comportamento é fundamentalmente diferente. Calculamos:

\[
\begin{aligned}
\int_1^b \frac{1}{x}\,dx &= \left[ \ln x \right]_1^b \\
&= \ln b
\end{aligned}
\]

Tomando o limite quando \(b \to +\infty\):
\[
\lim_{b \to +\infty} \ln b
= +\infty
\]

O limite não existe como valor finito e, portanto, a integral diverge.

## Integrais impróprias com descontinuidades infinitas

Um segundo tipo de integral imprópria ocorre quando \(f\) é ilimitada em algum ponto do intervalo. Suponha que \(f\) seja contínua em \((a,b]\), mas se torne ilimitada quando \(x \to a^+\). Então definimos:

\[
\int_a^b f(x)\,dx
\:=
\lim_{t \to a^+} \int_t^b f(x)\,dx
\]

desde que o limite exista e seja finito. De forma simétrica, se \(f\) é contínua em \([a,b)\), mas se torna ilimitada quando \(x \to b^-\), definimos:

\[
\int_a^b f(x)\,dx
\:=
\lim_{t \to b^-} \int_a^t f(x)\,dx
\]

Se a singularidade ocorre em um ponto interior \(c \in (a,b)\), a integral é dividida em \(c\):

\[
\begin{aligned}
\int_a^b f(x)\,dx &= \int_a^c f(x)\,dx \\
&+ \int_c^b f(x)\,dx
\end{aligned}
\]

desde que ambas as integrais convirjam separadamente.

## Exemplo 3

Para ilustrar o caso de uma descontinuidade infinita, calculamos uma integral cujo integrando explode em um dos extremos. Considere:

\[
\int_0^1 \frac{1}{\sqrt{x}}\,dx
\]

A função \(\frac{1}{\sqrt{x}}\) é ilimitada quando \(x \to 0^+\), então esta é uma integral imprópria do segundo tipo. Seguindo a definição, removemos a singularidade introduzindo um limite inferior \(t > 0\) e tomando o limite quando \(t \to 0^+\):

\[
\int_0^1 \frac{1}{\sqrt{x}}\,dx
\:=
\lim_{t \to 0^+} \int_t^1 x^{-1/2}\,dx
\]

Calculamos a primitiva:

\[
\begin{aligned}
\int x^{-1/2}\,dx &= 2x^{1/2} + c
\end{aligned}
\]

Avaliando em \([t,1]\):
\[
\begin{aligned}
\int_t^1 x^{-1/2}\,dx &= 2 - 2\sqrt{t}
\end{aligned}
\]

Tomando o limite quando \(t \to 0^+\):
\[
\lim_{t \to 0^+} (2 - 2\sqrt{t})
=2
\]
O limite existe e é finito, então a integral converge e é igual a 2.

## O Teste da \(p\)-Integral

Um exemplo de referência fundamental é a família de integrais:

\[
\int_1^{+\infty} \frac{1}{x^p}\,dx \tag{1}
\]

onde \(p\) é um parâmetro real. O comportamento dessa integral depende inteiramente de \(p\), e o resultado serve como referência para comparar integrandos mais complexos. Para \(p \neq 1\), calculamos:

\[
\begin{aligned}
\int_1^b x^{-p}\,dx &= \left[ \frac{x^{1-p}}{1-p} \right]_1^b \\
&= \frac{b^{1-p} - 1}{1-p}
\end{aligned}
\]

Tomando o limite quando \(b \to +\infty\), temos os seguintes casos:

|             |                           |                                   |
| ----------- | ------------------------- | --------------------------------- |
| \(p > 1\) | \(b^{1-p} \to 0\)       | converge para \(\dfrac{1}{p-1}\) |
| \(p = 1\) | \(\ln b \to +\infty\)   | diverge                          |
| \(p < 1\) | \(b^{1-p} \to +\infty\) | diverge                          |
Em resumo, a integral (1) converge se e somente se \(p > 1.\) Um resultado análogo vale próximo à origem. Para a integral:

\[
\int_0^1 \frac{1}{x^p}\,dx \tag{2}
\]

a singularidade agora está em \(x = 0\), e os papéis se invertem. A integral (2) converge se e somente se \(p < 1.\)

> O teste da \(p\)-integral ilustra um princípio fundamental: a convergência de uma integral imprópria é governada pela taxa com que o integrando decai ou explode. O que importa, em última análise, não é a forma exata da função, mas seu comportamento assintótico próximo ao infinito ou próximo ao ponto singular. Por essa razão, potências de \(x\) servem como modelos naturais de comparação em uma ampla variedade de argumentos de convergência.

## Convergência e comparação

Calcular diretamente uma integral imprópria nem sempre é viável e, muitas vezes, nem sequer é necessário. Em muitas situações, o que se precisa saber não é o valor exato da integral, mas simplesmente se ela converge ou diverge. Os princípios de comparação tornam possível responder a essa pergunta observando como o integrando se comporta, em vez de encontrar sua primitiva.

A ferramenta mais imediata é o teste da comparação direta. Suponha que \(0 \le f(x) \le g(x)\) para todo \(x \ge a\):

+ Se \(\int_a^{+\infty} g(x)\,dx\) converge, então \(\int_a^{+\infty} f(x)\,dx\) também converge.
+ Se \(\int_a^{+\infty} f(x)\,dx\) diverge, então \(\int_a^{+\infty} g(x)\,dx\) também diverge.

![Img. 2](svg/improper-integrals-2.svg)

> O raciocínio é simples: se uma função maior acumula apenas uma área finita, uma menor certamente não pode se sair pior; inversamente, se uma função menor já força a área a crescer sem limite, uma maior não tem esperança de permanecer finita.

Uma cota pontual nem sempre é fácil de estabelecer, e é aí que o teste da comparação por limite se torna útil. Se \(f(x), g(x) > 0\) e:

\[
\lim_{x \to +\infty} \frac{f(x)}{g(x)} = L \quad \quad 0 < L < +\infty
\]

então \(\int_a^{+\infty} f(x)\,dx\) e \(\int_a^{+\infty} g(x)\,dx\) ou ambas convergem ou ambas divergem. Quando duas funções são assintoticamente equivalentes, a convergência de uma implica a convergência da outra, e o mesmo vale para a divergência. A referência de escolha é quase sempre uma potência \(1/x^p\), cujo comportamento é totalmente caracterizado pelo teste da \(p\)-integral.

## Fluxograma

- `Integral imprópria a calcular`
  - **SE** a primitiva é conhecida
    - _aplique a definição via limite_
      substitua o limite infinito ou o extremo singular por um parâmetro e tome o limite
    - **SE** o limite é finito
      - _a integral converge_
    - `SENÃO`
      - _a integral diverge_
  - `SENÃO`
    - **SE** uma cota pontual \(0 \le f(x) \le g(x)\) está disponível
      - _aplique o teste da comparação direta_
    - `SENÃO`
      - _escolha uma referência \(1/x^p\) e aplique o teste da comparação por limite_

## Exemplo 4

Para ilustrar o teste da comparação por limite, considere a integral:

\[
\int_1^{+\infty} \frac{1}{x^2 + 1}\,dx
\]

Encontrar uma primitiva explícita é possível aqui, ela envolve \(\arctan x\), mas o objetivo do exemplo é diferente: queremos estabelecer a convergência sem calcular a integral, puramente comparando taxas assintóticas. Para \(x\) grande, o termo \(+1\) no denominador se torna desprezível em relação a \(x^2\), então o integrando se comporta como \(1/x^2\). Para tornar isso preciso, calculamos o limite:

\[
\begin{aligned}
\lim_{x \to +\infty} \frac{\dfrac{1}{x^2+1}}{\dfrac{1}{x^2}} &= \lim_{x \to +\infty} \frac{x^2}{x^2+1} \\
&= 1
\end{aligned}
\]

O limite é finito e estritamente positivo. Pelo teste da comparação por limite, as duas integrais

\[\int_1^{+\infty} \frac{1}{x^2+1}\,dx\] 
\[\int_1^{+\infty} \frac{1}{x^2}\,dx\] 

ou ambas convergem ou ambas divergem. Como a última converge pelo teste da \(p\)-integral com \(p = 2 > 1\), concluímos que
\[
\int_1^{+\infty} \frac{1}{x^2+1}\,dx
\]
também converge.

## Exemplo 5

Para ilustrar o teste da comparação direta, considere a integral:

\[
\int_2^{+\infty} \frac{\cos^2 x}{x^2}\,dx
\]

Como \(0 \le \cos^2 x \le 1\) para todo \(x\), o integrando satisfaz:

\[
0 \le \frac{\cos^2 x}{x^2} \le \frac{1}{x^2}
\]

A função \(1/x^2\) é integrável em \([2, +\infty)\) e, pelo teste da \(p\)-integral com \(p = 2 > 1\), a integral:

\[\int_2^{+\infty} \frac{1}{x^2}\,dx\]

converge. Pelo teste da comparação direta, a integral: 

\[\int_2^{+\infty} \frac{\cos^2 x}{x^2}\,dx\]

também converge.

## Convergência absoluta

Considere uma integral imprópria da forma:

\[
\int_a^{+\infty} f(x)\,dx
\]

Diz-se que essa integral converge absolutamente se a integral do valor absoluto também converge:

\[
\int_a^{+\infty} |f(x)|\,dx < +\infty
\]

A convergência absoluta implica convergência. Se \(\int_a^{+\infty} |f(x)|\,dx\) é finita, então \(\int_a^{+\infty} f(x)\,dx\) também converge. A recíproca não vale. A integral:

\[
\int_1^{+\infty} \frac{\sin x}{x}\,dx
\]

converge por integração por partes, enquanto: 

\[\int_1^{+\infty} \frac{|\sin x|}{x}\,dx\] 

diverge. Uma integral que converge, mas não converge absolutamente, diz-se que converge condicionalmente.
