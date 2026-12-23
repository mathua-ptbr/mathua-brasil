# Identidade Fundamental da Trigonometria


## Definição

A identidade fundamental da trigonometria é uma equação que conecta a trigonometria e a geometria, e deriva diretamente do teorema de Pitágoras, que relaciona os lados de um triângulo retângulo. Considere um triângulo retângulo cuja hipotenusa tem comprimento 1. Colocando o triângulo no círculo trigonométrico e denotando por \(\theta\) um ângulo na origem, os dois catetos têm comprimentos iguais a \(\sin(\theta)\) e \(\cos(\theta)\), respectivamente.

A identidade assume a forma

\[
\sin^2\theta + \cos^2\theta = 1
\]

onde \(\sin^2\theta\) representa \((\sin\theta)^2\) e \(\cos^2\theta\) representa \((\cos\theta)^2\). Para ver por que isso vale, lembre-se de que o teorema de Pitágoras afirma que, em qualquer triângulo retângulo, o quadrado da hipotenusa é igual à soma dos quadrados dos dois catetos.

![Triângulo retângulo inscrito no círculo trigonométrico](svg/right-triangle-unit-circle.svg)

![Diagrama do teorema de Pitágoras](svg/pythagorean-theorem.svg)

Denotando a hipotenusa por \(c\) e os catetos por \(a\) e \(b\), o teorema se escreve

\[
a^2 + b^2 = c^2
\]

Colocando o triângulo dentro do círculo trigonométrico, a hipotenusa \(c\) coincide com o
raio do círculo, que por definição é igual a um. Substituindo \(c = 1\), \(a =
\sin\theta\) e \(b = \cos\theta\) na equação acima, obtém-se diretamente a identidade
fundamental da trigonometria.


A identidade fundamental da trigonometria torna possível expressar cada uma das duas funções em termos
da outra. Isolando o seno, obtém-se

\[
\sin\theta = \pm \sqrt{1 - \cos^2\theta}
\]

e isolando o cosseno, obtém-se:

\[
\cos\theta = \pm \sqrt{1 - \sin^2\theta}
\]

Em cada caso, o sinal depende do quadrante em que \(\theta\) se encontra. No primeiro quadrante, ambas as funções são positivas, então aplica-se a raiz quadrada positiva; nos demais quadrantes, o sinal deve ser escolhido de acordo com o sinal conhecido da função correspondente naquela região.


A mesma identidade também dá origem a duas outras relações, uma envolvendo tangente e secante, a outra envolvendo cotangente e
cossecante.

Para obter a primeira, divida ambos os lados de \(\sin^2\theta + \cos^2\theta = 1\) por \(\cos^2\theta\):

\[
\frac{\sin^2\theta}{\cos^2\theta} + \frac{\cos^2\theta}{\cos^2\theta} = \frac{1}{\cos^2\theta}
\]

Reconhecendo que \(\sin\theta / \cos\theta = \tan\theta\) e \(1/\cos\theta = \sec\theta\), a equação se reduz a:

\[
\tan^2\theta + 1 = \sec^2\theta
\]

Para obter a segunda, divida ambos os lados por \(\sin^2\theta\):

\[
\frac{\sin^2\theta}{\sin^2\theta} + \frac{\cos^2\theta}{\sin^2\theta} = \frac{1}{\sin^2\theta}
\]

Como \(\cos\theta / \sin\theta = \cot\theta\) e \(1/\sin\theta = \csc\theta\), isso se simplifica para:

\[
1 + \cot^2\theta = \csc^2\theta
\]

As três identidades obtidas, juntamente com a identidade fundamental original, formam a base da maioria das manipulações algébricas encontradas em trigonometria.

## Restrições de domínio

As identidades:

\[\tan^2\theta + 1 = \sec^2\theta\]
\[1 + \cot^2\theta = \csc^2\theta\]

valem apenas onde as respectivas divisões estão definidas. Dividir por \(\cos^2\theta\) é válido para todos os \(\theta\) que não são múltiplos ímpares de \(\dfrac{\pi}{2}\), pois esses são precisamente os valores em que \(\cos\theta = 0\) e \(\tan\theta\) e \(\sec\theta\) não estão definidas.

Da mesma forma, dividir por \(\sin^2\theta\) exige \(\sin\theta \neq 0\), o que exclui todos os múltiplos inteiros de \(\pi\), onde \(\cot\theta\) e \(\csc\theta\) não estão definidas. A identidade original \(\sin^2\theta + \cos^2\theta = 1\), por outro lado, vale para todo valor real de \(\theta\) sem exceção.

Essa coincidência entre as restrições de domínio e os domínios naturais de \(\tan\), \(\sec\), \(\cot\) e \(\csc\) não é acidental. Essas quatro funções são definidas precisamente como razões envolvendo seno e cosseno, de modo que os valores excluídos de seus domínios são exatamente aqueles em que o denominador correspondente se anula. As restrições que aparecem ao deduzir as identidades por divisão são, portanto, as mesmas restrições que definem as próprias funções, e não poderiam ser diferentes.

## Validade para ângulos arbitrários

O argumento geométrico apresentado acima estabelece a identidade para ângulos agudos, pois se baseia na interpretação do seno e do cosseno como os comprimentos dos catetos de um triângulo retângulo. Essa interpretação deixa de fazer sentido quando \(\theta\) é obtuso, negativo ou maior que \(2\pi\), e uma fundamentação mais geral é, portanto, necessária.

A abordagem padrão é definir o seno e o cosseno analiticamente por meio do círculo trigonométrico. Para qualquer número real \(\theta\), define-se \(\cos\theta\) e \(\sin\theta\) como as coordenadas do ponto obtido ao percorrer uma distância \(\theta\) ao longo do círculo trigonométrico a partir de \((1, 0)\), com a convenção de que valores positivos correspondem ao movimento no sentido anti-horário.

Sob essa definição, o ponto \((\cos\theta, \sin\theta)\) pertence ao círculo trigonométrico por construção, e a equação do círculo trigonométrico é \(x^2 + y^2 = 1\). Substituindo \(x = \cos\theta\) e \(y = \sin\theta\), obtém-se:

\[
\cos^2\theta + \sin^2\theta = 1
\]

para todo valor real de \(\theta\), sem qualquer restrição quanto ao quadrante ou à magnitude do ângulo. A identidade não é, portanto, uma consequência da geometria do triângulo, mas uma expressão direta da definição das funções trigonométricas na reta real.

## Exemplo 1

A identidade fundamental da trigonometria é frequentemente útil para simplificar expressões que, à primeira vista, não parecem envolvê-la. A expressão a seguir ilustra como reconhecer uma estrutura algébrica no numerador pode reduzir uma fração aparentemente não trivial a uma constante. Considere a expressão:

\[
\frac{\sin^4\theta - \cos^4\theta}{\sin^2\theta - \cos^2\theta}
\]

O numerador é uma diferença de dois quadrados e se fatora da seguinte forma:

\[
\sin^4\theta - \cos^4\theta = (\sin^2\theta + \cos^2\theta)(\sin^2\theta - \cos^2\theta)
\]

Como \(\sin^2\theta + \cos^2\theta = 1\) pela identidade fundamental, o numerador se reduz a \(\sin^2\theta - \cos^2\theta\). A expressão, portanto, se simplifica para:

\[
\frac{\sin^2\theta - \cos^2\theta}{\sin^2\theta - \cos^2\theta} = 1
\]

desde que \(\sin^2\theta \neq \cos^2\theta\), ou seja, para todos os \(\theta\) que não são múltiplos ímpares de \(\dfrac{\pi}{4}\).

## Reescrevendo expressões em uma única função

Uma exigência comum no cálculo e na análise matemática é reescrever uma expressão trigonométrica de modo que ela envolva apenas uma função. As três identidades fundamentais fornecem uma maneira sistemática de fazer isso, e a técnica aparece repetidamente em uma ampla variedade de problemas, desde a simplificação de expressões trigonométricas até o cálculo de integrais e a resolução de equações diferenciais.

A partir da identidade fundamental:

\[\sin^2\theta + \cos^2\theta = 1\]

obtemos as duas regras de substituição:

\[\sin^2\theta = 1 - \cos^2\theta\]
\[\cos^2\theta = 1 - \sin^2\theta\]

Estas permitem que qualquer expressão polinomial em seno e cosseno seja reduzida a um polinômio em apenas uma delas. Por exemplo, uma expressão da forma:

\[\sin^2\theta + 2\sin\theta\cos\theta + \cos^2\theta\]

pode ser simplificada observando que: \(\sin^2\theta + \cos^2\theta = 1\), restando \(1 + 2\sin\theta\cos\theta\), que é reconhecível como \(1 + \sin 2\theta\).

As identidades derivadas servem ao mesmo propósito para expressões envolvendo as funções recíprocas e as razões. A partir de \(\tan^2\theta + 1 = \sec^2\theta\), obtém-se \(\tan^2\theta = \sec^2\theta - 1\), o que é útil sempre que uma expressão mistura \(\tan\theta\) e \(\sec\theta\) e é necessária uma redução a uma única função.

Da mesma forma, a partir de \(1 + \cot^2\theta = \csc^2\theta\), obtém-se \(\cot^2\theta = \csc^2\theta - 1\), permitindo que expressões em \(\cot\theta\) e \(\csc\theta\) sejam escritas apenas em termos de \(\csc\theta\).

Muitas integrais padrão exigem que o integrando seja expresso em uma forma que corresponda a um padrão conhecido antes que uma substituição possa ser aplicada. A integral de \(\tan^2\theta\), por exemplo, não é imediatamente redutível por regras elementares. Substituindo \(\tan^2\theta = \sec^2\theta - 1\), reescreve-se o integrando como uma diferença de dois termos, cada um dos quais é simples de integrar:

\[
\begin{align}
\int \tan^2\theta \\, d\theta &= \int (\sec^2\theta - 1) \\, d\theta \\\\[6pt]
&= \int \sec^2\theta \\, d\theta \\, - \int d\theta \\\\[6pt]
&= \tan\theta - \theta + c
\end{align}
\]

O mesmo princípio está por trás da substituição trigonométrica, em que expressões envolvendo radicais como \(\sqrt{1 - x^2}\) ou \(\sqrt{1 + x^2}\) são tratadas introduzindo uma variável trigonométrica e, em seguida, aplicando a identidade fundamental apropriada para eliminar o radical completamente. No caso de \(\sqrt{1 - x^2}\), a substituição \(x = \sin\theta\) transforma o radical da seguinte forma:

\[
\sqrt{1 - x^2} = \sqrt{1 - \sin^2\theta} = \sqrt{\cos^2\theta} = |\cos\theta|
\]

que se reduz a \(\cos\theta\) sempre que \(\theta \in \left[-\dfrac{\pi}{2}, \dfrac{\pi}{2}\right]\), o intervalo padrão escolhido para essa substituição. O radical foi eliminado completamente, e a integral resultante envolve apenas funções trigonométricas, às quais as técnicas padrão se aplicam diretamente.

## Exemplo 2

A substituição \(x = \sin\theta\) é uma técnica padrão para integrais que contêm o radical \(\sqrt{1 - x^2}\). A identidade fundamental é o que torna a substituição eficaz: ela garante que o radical se reduz a uma única função trigonométrica, eliminando completamente a raiz quadrada. Considere a seguinte integral:

\[
\int \sqrt{1 - x^2} \\, dx
\]

Fazendo \(x = \sin\theta\), com \(\theta \in \left[-\dfrac{\pi}{2}, \dfrac{\pi}{2}\right]\), obtém-se \(dx = \cos\theta \\, d\theta\). O radical se transforma da seguinte forma:

\[
\sqrt{1 - x^2} = \sqrt{1 - \sin^2\theta} = \sqrt{\cos^2\theta} = \cos\theta
\]

onde o último passo usa o fato de que \(\cos\theta \geq 0\) no intervalo escolhido. Substituindo na integral, obtém-se:

\[
\int \sqrt{1 - x^2} \\, dx = \int \cos\theta \cdot \cos\theta \\, d\theta = \int \cos^2\theta \\, d\theta
\]

O integrando \(\cos^2\theta\) é tratado por meio da identidade \(\cos^2\theta = \dfrac{1 + \cos 2\theta}{2}\), que fornece:

\[
\begin{align}
\int \cos^2\theta \\, d\theta &= \int \frac{1 + \cos 2\theta}{2} \\, d\theta \\\\[6pt]
&= \frac{\theta}{2} + \frac{\sin 2\theta}{4} + c
\end{align}
\]

Resta retornar à variável original. Como \(x = \sin\theta\), tem-se \(\theta = \arcsin x\). Para o termo \(\sin 2\theta\), a fórmula do arco duplo fornece \(\sin 2\theta = 2\sin\theta\cos\theta = 2x\sqrt{1-x^2}\).

A solução é, portanto:

\[
\int \sqrt{1 - x^2} \\, dx = \frac{\arcsin x}{2} + \frac{x\sqrt{1 - x^2}}{2} + c
\]

> Esta é a fórmula da área de um semicírculo de raio unitário, como esperado a partir da interpretação geométrica do integrando.

## Conexão com a fórmula de Euler

A identidade fundamental da trigonometria admite uma demonstração especialmente transparente quando as funções trigonométricas são estendidas ao plano complexo. A fórmula de Euler afirma que, para qualquer \(\theta\) real, a exponencial complexa satisfaz:

\[e^{i\theta} = \cos\theta + i\sin\theta\]

Como \(e^{i\theta}\) pertence ao círculo trigonométrico no plano complexo, seu módulo é igual a um. Calculando o módulo ao quadrado diretamente, obtém-se:

\[
|e^{i\theta}|^2 = \cos^2\theta + \sin^2\theta = 1
\]

o que recupera a identidade fundamental da trigonometria como consequência imediata da definição da função exponencial no eixo imaginário.
