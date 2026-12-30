> Conteúdo adaptado de [Algebrica](https://algebrica.org/indeterminate-forms/), CC BY-NC 4.0

## O que são formas indeterminadas?

Ao trabalhar com limites, frequentemente nos deparamos com expressões como estas:

\[\frac{0}{0} \qquad \frac{\infty}{\infty} \qquad 0 \cdot \infty \qquad \infty - \infty \]

\[1^{\infty} \qquad 0^{0} \qquad \infty^{0} \]

Estas são chamadas de **formas indeterminadas** porque o valor do limite não pode ser determinado apenas observando-as. [Funções](<../functions/>) diferentes podem produzir a mesma forma simbólica e ainda assim levar a resultados completamente distintos. Nesta seção, veremos o que essas formas significam, por que são chamadas de indeterminadas e como trabalhar com elas.

Em termos simples, uma forma indeterminada não representa um número específico. Ela indica que a substituição direta não é suficiente para encontrar o limite. Por exemplo, suponha que temos duas funções, \(f(x)\) e \(g(x)\), ambas tendendo a zero quando \(x\) se aproxima de algum valor \(a\):

\[\lim_{x \to a} f(x) = 0 \qquad \text{e} \qquad \lim_{x \to a} g(x) = 0 \]

Se tentarmos encontrar o limite da razão entre elas, a substituição direta leva a:

\[\lim_{x \to a} \frac{f(x)}{g(x)} \to \frac{0}{0} \]

É aqui que o problema começa. Essa notação, por si só, não nos diz como a razão se comportará. Dependendo de como \(f(x)\) e \(g(x)\) se aproximam de zero, o limite pode ser qualquer número finito, zero, infinito, ou pode não existir. A forma indeterminada não resolve o problema, ela sinaliza que uma análise mais aprofundada é necessária.


Antes de analisar cada forma, três considerações fundamentais devem ser observadas:

  * Uma forma indeterminada não representa um número específico.
  * Ela não significa uma igualdade.
  * Ela serve como um rótulo que descreve o comportamento limite das expressões envolvidas.


## A forma \( \frac{0}{0} \)

Esta é a forma indeterminada que você encontrará com mais frequência. Ela geralmente aparece quando tanto o numerador quanto o denominador se anulam no mesmo valor. Muitas vezes, é possível simplificar a expressão usando álgebra antes de encontrar o limite. Por exemplo:

\[\lim_{x \to 2} \frac{x^2 - 4}{x - 2} \]

A substituição direta fornece \(\dfrac{0}{0}\). Fatorando o numerador, obtemos:

\[x^2 - 4 = (x - 2)(x + 2) \]

logo, para \(x \neq 2\):

\[\frac{x^2 - 4}{x - 2} = x + 2 \]

Assim, obtemos:

\[\lim_{x \to 2} \frac{x^2 - 4}{x - 2} = 4 \]

###### Uma vez que simplificamos e vemos a estrutura subjacente, a forma indeterminada desaparece. Em problemas mais avançados, podemos usar a [Regra de L’Hôpital](<../hopital-rule/>) para resolver esse tipo de limite, desde que as condições para a regra sejam satisfeitas.

## A forma \( \dfrac{\infty}{\infty} \)

Esta forma surge quando tanto o numerador quanto o denominador divergem. Por exemplo, considere o seguinte limite:

\[\lim_{x \to \infty} \frac{3x^2 + 1}{2x^2 - 5} \]

A substituição direta fornece \(\dfrac{\infty}{\infty}\). Para resolver isso, colocamos em evidência a maior potência de \(x\):

\[\begin{align} \frac{3x^2 + 1}{2x^2 - 5} &= \frac{x^2(3 + 1/x^2)}{x^2(2 - 5/x^2)} \\\\[6pt] &= \frac{3 + 1/x^2}{2 - 5/x^2} \end{align} \]

Quando \(x \to \infty\), os termos \(1/x^2\) e \(5/x^2\) tendem a zero, então o limite se torna:

\[\lim_{x \to \infty} \frac{3x^2 + 1}{2x^2 - 5} = \frac{3}{2} \]

###### Mais uma vez, apenas olhar para os símbolos não é suficiente. A maneira como os termos se comportam para valores grandes de \(x\) determina a resposta.

## A forma \( 0 \cdot \infty \)

Esta forma surge quando um fator se aproxima de zero enquanto o outro cresce sem limite. Por exemplo:

\[\lim_{x \to 0^+} x \ln x \]

Quando \(x\) se aproxima de zero pela direita, \(\ln x\) torna-se cada vez mais negativo, então o produto assume a forma \(0 \cdot (-\infty)\). Para resolver isso, reescrevemos a expressão como uma razão:

\[x \ln x = \frac{\ln x}{1/x} \]

Agora, quando \(x \to 0^+\) temos que:

\[\ln x \to -\infty \qquad \frac{1}{x} \to +\infty \]

assim obtemos a forma \(\dfrac{-\infty}{+\infty}\), que pode ser resolvida usando comparação assintótica ou a [Regra de L’Hôpital.](<../hopital-rule/>)

O resultado é:

\[\lim_{x \to 0^+} x \ln x = 0 \]

###### O passo fundamental é transformar o produto em um quociente, o que traz o problema de volta a uma forma mais familiar.

## A forma \( \infty - \infty \)

Esta forma pode esconder como quantidades divergentes se cancelam mutuamente. Por exemplo, considere o seguinte limite:

\[\lim_{x \to \infty} \left( \sqrt{x^2 + x} - x \right) \]

Ambos os termos crescem sem limite, o que fornece a forma \(\infty - \infty\). Para resolver isso, racionalizamos a expressão multiplicando e dividindo pelo conjugado:

\[\begin{align} \sqrt{x^2 + x} - x &= \frac{\left(\sqrt{x^2 + x} - x\right)\left(\sqrt{x^2 + x} + x\right)}{\sqrt{x^2 + x} + x} \\\\[6pt] &= \frac{x^2 + x - x^2}{\sqrt{x^2 + x} + x} \\\\[6pt] &= \frac{x}{\sqrt{x^2 + x} + x} \end{align} \]

Em seguida, colocamos \(x\) em evidência no denominador:

\[\begin{align} \frac{x}{\sqrt{x^2 + x} + x} &= \frac{x}{x\left(\sqrt{1 + 1/x} + 1\right)} \\\ &= \frac{1}{\sqrt{1 + 1/x} + 1} \end{align} \]

Tomando o limite quando \(x \to \infty\):

\[\lim_{x \to \infty} \frac{1}{\sqrt{1 + 1/x} + 1} = \frac{1}{\sqrt{1} + 1} = \frac{1}{2} \]

###### Após a simplificação, a aparente divergência desaparece e o limite acaba sendo finito.

## Justificativa para o uso do conjugado

Na análise da forma \(\infty - \infty\), emprega-se o conjugado, uma expressão idêntica à original, exceto que o sinal entre seus termos é invertido. A justificativa para essa abordagem é examinada a seguir. Considere o limite:

\[\lim_{x \to \infty} \left(\sqrt{x^2 + 2x + 3} - x\right) \]

Ambos os termos aumentam sem limite; assim, a substituição direta resulta na forma indeterminada \(\infty - \infty\). A questão principal não é a divergência em si, mas o fato de que as duas quantidades crescem na mesma ordem dominante. A subtração entre elas oculta um possível cancelamento dos termos dominantes. Se a expressão permanecer inalterada, não é possível determinar o que resta após os componentes dominantes se compensarem. Multiplicar e dividir pelo conjugado torna esse cancelamento explícito:

\[\begin{align} \frac{\left(\sqrt{x^2 + 2x + 3} - x\right)\left(\sqrt{x^2 + 2x + 3} + x\right)}{\sqrt{x^2 + 2x + 3} + x} &= \frac{x^2 + 2x + 3 - x^2}{\sqrt{x^2 + 2x + 3} + x} \\\\[6pt] &= \frac{2x + 3}{\sqrt{x^2 + 2x + 3} + x} \end{align} \]

A diferença original agora está expressa como um quociente. O termo dominante \(x^2\) é eliminado, e a expressão restante pode ser analisada mais a fundo colocando \(x\) em evidência tanto no numerador quanto no denominador:

\[\begin{align} \frac{2x + 3}{\sqrt{x^2 + 2x + 3} + x} &= \frac{x\left(2 + 3/x\right)}{x\left(\sqrt{1 + 2/x + 3/x^2} + 1\right)} \\\\[6pt] &= \frac{2 + 3/x}{\sqrt{1 + 2/x + 3/x^2} + 1} \end{align} \]

Quando \(x \to \infty\), os termos \(3/x\), \(2/x\) e \(3/x^2\) tendem a zero, e o limite se simplifica para:

\[\lim_{x \to \infty} \left(\sqrt{x^2 + 2x + 3} - x\right) = \frac{2}{1 + 1} = 1 \]

###### O uso do conjugado expõe o cancelamento dos termos dominantes e revela a verdadeira ordem de crescimento da expressão. Os termos dominantes \(x^2\) se cancelam, e o comportamento é governado por termos de ordem inferior. Essa perspectiva se conecta naturalmente com a notação [Big O](<../big-o-notation/>) e [little-o](<../little-o-notation/>), em que os limites são compreendidos comparando taxas de crescimento relativas.

## Formas indeterminadas exponenciais

Ao trabalhar com limites que envolvem expressões exponenciais, três formas indeterminadas adicionais podem aparecer:

\[1^{\infty} \qquad 0^{0} \qquad \infty^{0} \]

Estas surgem em expressões da forma:

\[\lim_{x \to a} F(x)^{G(x)} \]

em que a base e o expoente se comportam de maneiras conflitantes. Como nas outras formas indeterminadas, a aparência simbólica por si só não é suficiente para determinar o resultado. Para lidar com esses casos, usamos a transformação logarítmica. Tomar o [logaritmo](<../logarithms/>) converte a estrutura exponencial em um produto, que pode então ser reescrito como uma razão e resolvido usando métodos como a Regra de L’Hôpital. O procedimento é o seguinte. Suponha que queremos calcular:

\[L = \lim_{x \to a} F(x)^{G(x)} \]

Tomando o logaritmo natural de ambos os lados, obtemos:

\[\ln L = \lim_{x \to a} G(x) \ln F(x) \]

Isso reduz o problema a um limite da forma \(0 \cdot \infty\) ou \(\dfrac{0}{0}\), ambos os quais já sabemos como tratar. Uma vez encontrado \(\ln L\), recuperamos o limite original como \(L = e^{\ln L}\). Como exemplo concreto, considere:

\[\lim_{x \to 0} (1 + x)^{1/x} \]

Este tem a forma \(1^{\infty}\). Igualando \(L\) ao limite e tomando o logaritmo:

\[\ln L = \lim_{x \to 0} \frac{\ln(1 + x)}{x} \]

Esta agora é uma forma \(\dfrac{0}{0}\). Aplicando a Regra de L’Hôpital, derivamos o numerador e o denominador separadamente:

\[\lim_{x \to 0} \frac{\ln(1 + x)}{x} = \lim_{x \to 0} \frac{1/(1+x)}{1} = 1 \]

Portanto, obtemos:

\[L = e^{1} = e \]

###### A forma exponencial contém uma estrutura de quociente oculta. Aplicar uma transformação logarítmica torna essa estrutura mais fácil de ver.

Todas as sete formas indeterminadas compartilham uma limitação fundamental: a expressão simbólica por si só não determina o valor do limite. O fator crítico é sempre a taxa relativa com que as quantidades envolvidas crescem ou diminuem. Reconhecer a forma indeterminada é apenas o passo inicial; determinar o limite exige uma análise mais detalhada das funções envolvidas.

## Redução estrutural de formas indeterminadas

|   
---|---  
\[\dfrac{0}{0}\]| Fatorar e simplificar, ou aplicar a [Regra de L’Hôpital](<../hopital-rule/>)  
\[\dfrac{\infty}{\infty}\]| Colocar o termo dominante em evidência, ou aplicar a Regra de L’Hôpital  
\[0 \cdot \infty\]| Reescrever como \(\dfrac{0}{1/\infty}\) ou \(\dfrac{\infty}{1/0}\) para obter \(\dfrac{0}{0}\) ou \(\dfrac{\infty}{\infty}\)  
\[\infty - \infty\]| Multiplicar pelo conjugado, ou encontrar um denominador comum  
\[1^{\infty}\]| Tomar o logaritmo e reduzir a \(0 \cdot \infty\)  
\[0^{0}\]| Tomar o logaritmo e reduzir a \(0 \cdot \infty\)  
\[\infty^{0}\]| Tomar o logaritmo e reduzir a \(0 \cdot \infty\)  
  
## Referências selecionadas

  * **MIT, D.J. Kleitman**. [Indeterminate Forms and L’Hôpital’s Rule](https://math.mit.edu/~djk/18_01/chapter26/contents.html)

  * **UC Davis, D. Kouba**. [Determining Limits Using L’Hôpital’s Rule](https://www.math.ucdavis.edu/~kouba/CalcOneDIRECTORY/lhopitaldirectory/LHopital.html)

  * **UC Davis, R. Marx**. [Indeterminate Forms and Limits](https://www.math.ucdavis.edu/~marx/Sec.%208.6.pdf)

  * **Harvard University, O. Knill**. [Infinity and Indeterminate Forms](https://people.math.harvard.edu/~knill/teaching/math1a2024/handouts/lecture10.pdf)

  * **University of Toronto – J. Campesato**. [Indeterminate Forms and L’Hôpital’s Rule](https://www.math.toronto.edu/campesat/ens/1819/lec21-1128.pdf)
