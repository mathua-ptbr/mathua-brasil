> Conteúdo adaptado de [Algebrica](https://algebrica.org/taylor-series/), CC BY-NC 4.0

## Introdução

A ideia por trás de uma série de Taylor é substituir uma função por um [polinômio](<../polynomials/>) infinito cujos coeficientes são inteiramente determinados pelo comportamento local da função em um único ponto. Essa perspectiva reduz o estudo de uma ampla classe de [funções](<../functions/>) à manipulação algébrica de [séries de potências](<../power-series/>) e, ao mesmo tempo, fornece uma maneira construtiva de aproximar valores que, de outro modo, seriam inacessíveis por meios elementares.

Ao longo desta página, assumiremos familiaridade com a noção de [derivada](<../derivatives/>) de ordem arbitrária e com a teoria básica das séries de potências, em particular com a noção de raio de convergência.

## Funções analíticas e o problema motivador

Seja \(f\) uma função real definida em um intervalo aberto que contém o ponto \(a\). A questão que queremos abordar é se é possível representar \(f\) em uma vizinhança de \(a\) por meio de uma expressão da forma:

\[f(x) = \sum_{n=0}^{\infty} c_n (x-a)^n \]

Os coeficientes \(c_n\) são [números reais](<../real-numbers/>) e a série converge em algum [intervalo](<../intervals/>) centrado em \(a\). Quando tal representação existe com raio de convergência positivo, diz-se que a função é analítica em \(a\).


A classe das funções analíticas é, no entanto, extremamente rica e inclui essencialmente toda função elementar em seu [domínio](<../determining-the-domain-of-a-function/>): polinômios, [exponenciais](<../exponential-function/>), [logaritmos](<../logarithmic-function/>) na semirreta positiva, funções trigonométricas e hiperbólicas, [funções racionais](<../rational-functions/>) longe de seus polos e raízes longe de pontos de ramificação. As funções que deixam de ser analíticas em um dado ponto são aquelas que exibem um comportamento singular ali, como uma tangente vertical, um valor infinito ou alguma forma de oscilação irregular.

## Determinação dos coeficientes

A observação principal é que, se existe uma representação da forma escrita acima, então os coeficientes \(c_n\) são determinados por \(f\) e suas derivadas em \(a\). Para ver isso, lembre-se de que, dentro do raio de convergência, uma série de potências pode ser diferenciada termo a termo, e a série resultante tem o mesmo raio de convergência que a original. Fazendo \(x = a\) na série original, resta apenas o termo com \(n = 0\), de modo que obtemos:

\[c_0 = f(a) \]

Diferenciando uma vez e avaliando novamente em \(a\), eliminam-se todos os termos, exceto o correspondente a \(n = 1\), o que resulta em:

\[c_1 = f'(a) \]

Diferenciando duas vezes, surge um fator \(2 \cdot 1\) na frente de \(c_2\), de modo que:

\[c_2 = \frac{f''(a)}{2!} \]

Iterando esse procedimento, a \(N\)-ésima derivada da série avaliada em \(a\) produz um único termo não nulo, que carrega o [fatorial](<../factorial/>) \(N!\) e o coeficiente \(c_N\). A fórmula geral é, portanto:

\[c_n = \frac{f^{(n)}(a)}{n!} \]

Esse cálculo, que é essencialmente algébrico uma vez justificada a diferenciação termo a termo, é o conteúdo do enunciado a seguir.

## O teorema da série de Taylor

Seja \(f\) analítica em \(a\), de modo que existam coeficientes \(c_n\) e um raio positivo \(R\) para os quais, para \(|x-a| < R\), vale:

\[f(x) = \sum_{n=0}^{\infty} c_n (x-a)^n \]

Então os coeficientes são dados por:

\[c_n = \frac{f^{(n)}(a)}{n!} \qquad n = 0, 1, 2, \dots \]

A representação assume a forma explícita:

\[f(x) = \sum_{n=0}^{\infty} \frac{f^{(n)}(a)}{n!} (x-a)^n \]

Essa expressão é chamada de série de Taylor de \(f\) centrada em \(a\). Quando o centro é escolhido na origem (quando \(a = 0\)), a série é chamada de série de Maclaurin de \(f\).

> Uma fonte comum de confusão diz respeito ao significado dos símbolos \(f^{(n)}(a)\). Esses são números reais, obtidos calculando a \(n\)-ésima derivada como função de \(x\) e, em seguida, avaliando no centro \(a\). Eles não são funções de \(x\), e a variável \(x\) aparece apenas por meio dos fatores \((x-a)^n\).

## Polinômios de Taylor e a fórmula com resto

Na prática, a série infinita não pode ser somada exatamente, e trunca-se após um número finito de termos. O polinômio a seguir é chamado de polinômio de Taylor de \(f\) de ordem \(N\) centrado em \(a\):

\[T_N(x) = \sum_{n=0}^{N} \frac{f^{(n)}(a)}{n!} (x-a)^n \]

O primeiro caso não trivial, correspondente a \(N = 1\), recupera a aproximação linear:

\[T_1(x) = f(a) + f'(a)(x-a) \]

cujo gráfico é a reta tangente a \(f\) em \(a\). Polinômios de Taylor de ordem superior fornecem aproximações locais sucessivamente melhores, no sentido de que compartilham com \(f\) um número crescente de [derivadas](<../derivatives/>) no centro. A discrepância entre a função e seu polinômio de Taylor de ordem \(N\) é chamada de resto de ordem \(N\) e é denotada por:

\[R_N(x) = f(x) - T_N(x) \]

Se \(f\) é de classe \(C^{N+1}\) em um intervalo que contém tanto \(a\) quanto \(x\), então existe um ponto \(\xi\) estritamente entre \(a\) e \(x\) tal que:

\[R_N(x) = \frac{f^{(N+1)}(\xi)}{(N+1)!} (x-a)^{N+1} \]

Dizer que a série de Taylor de \(f\) converge para \(f\) em um intervalo é, portanto, equivalente a dizer que \(R_N(x) \to 0\) quando \(N \to \infty\) para todo \(x\) nesse intervalo.

> A mera existência de todas as derivadas de \(f\) em \(a\) é suficiente para escrever formalmente a série de Taylor, mas não garante que a série convirja para \(f\). A convergência deve ser verificada separadamente, e esse é precisamente o papel do resto.

## Série de Maclaurin da função exponencial

Considere a função \(f(x) = e^x\), que satisfaz a identidade diferencial elementar \(f'(x) = f(x)\). Toda derivada de \(f\) coincide com a própria \(f\) e, avaliando na origem, para todo \(n \geq 0\), obtemos:

\[f^{(n)}(0) = e^0 = 1 \]

Os coeficientes de Maclaurin são, portanto, \(c_n = 1/n!\), e a série resultante é:

\[e^x = \sum_{n=0}^{\infty} \frac{x^n}{n!} = 1 + x + \frac{x^2}{2!} + \frac{x^3}{3!} + \cdots \]

Para estabelecer a convergência para todo \(x\) real, basta aplicar o teste da razão aos valores absolutos dos termos:

\[\lim_{n \to \infty} \left| \frac{x^{n+1}/(n+1)!}{x^n/n!} \right| = \lim_{n \to \infty} \frac{|x|}{n+1} = 0 \]

Como o limite é zero independentemente de \(x\), a série converge absolutamente em toda a reta real, e pode-se verificar, por meio do resto de Lagrange, que sua soma é precisamente \(e^x\).

## Série de Maclaurin do seno e do cosseno

As funções [seno](<../sine-function/>) e [cosseno](<../cosine-function/>) são talvez o exemplo mais instrutivo, porque suas derivadas se repetem em um ciclo de comprimento quatro. Para \(f(x) = \sin x\), temos:

\[\begin{aligned} f(x) &= \sin x \\\\[6pt] f'(x) &= \cos x \\\\[6pt] f''(x) &= -\sin x \\\\[6pt] f^{\prime''}(x) &= -\cos x \end{aligned} \]

A partir da quarta derivada, o padrão se repete. Avaliando na origem, obtemos a seguinte sequência:

\[0, 1, 0, -1, 0, 1, 0, -1, \dots\]

De modo que todos os coeficientes de índice par se anulam e os de índice ímpar alternam em sinal. Substituindo na fórmula geral, obtemos:

\[\sin x = \sum_{n=0}^{\infty} (-1)^n \frac{x^{2n+1}}{(2n+1)!} = x - \frac{x^3}{3!} + \frac{x^5}{5!} - \frac{x^7}{7!} + \cdots \]

Um cálculo análogo, partindo de \(f(x) = \cos x\), fornece:

\[\cos x = \sum_{n=0}^{\infty} (-1)^n \frac{x^{2n}}{(2n)!} = 1 - \frac{x^2}{2!} + \frac{x^4}{4!} - \frac{x^6}{6!} + \cdots \]

O teste da razão, aplicado como no caso da exponencial, mostra que ambas as séries convergem para todo \(x\) real. Observe que as mesmas séries, interpretadas com [argumentos complexos](<../complex-numbers-introduction/>), são a base da identidade de Euler \(e^{ix} = \cos x + i \sin x\), mas essa conexão está além do escopo da presente discussão.

> O fato de que a série de Maclaurin de \(\sin x\) contém apenas potências ímpares, e a de \(\cos x\) apenas potências pares, é uma manifestação da [paridade](<../even-and-odd-functions/>) dessas funções: \(\sin\) é ímpar e \(\cos\) é par.

## Série de Maclaurin do logaritmo

A [função logarítmica](<../logarithmic-function/>) apresenta uma sutileza adicional, porque \(\ln x\) não está definida na origem. Para obter uma série de Maclaurin, consideramos, portanto, a função deslocada \(f(x) = \ln(1+x)\), que está bem definida e é infinitamente diferenciável no intervalo \((-1, +\infty)\). Calculando as derivadas sucessivas, encontramos:

\[f^{(n)}(x) = (-1)^{n-1} \frac{(n-1)!}{(1+x)^n} \qquad \text{para } n \geq 1 \]

Avaliando na origem, obtemos \(f^{(n)}(0) = (-1)^{n-1} (n-1)!\). Os coeficientes correspondentes são \(c_n = (-1)^{n-1}/n\), e a série de Maclaurin é:

\[\ln(1+x) = \sum_{n=1}^{\infty} (-1)^{n-1} \frac{x^n}{n} = x - \frac{x^2}{2} + \frac{x^3}{3} - \frac{x^4}{4} + \cdots \]

O teste da razão mostra que o raio de convergência é exatamente igual a 1, e uma análise mais delicada na fronteira estabelece a convergência em \(x = 1\), com a célebre identidade:

\[\ln 2 = 1 - \frac{1}{2} + \frac{1}{3} - \frac{1}{4} + \cdots\]

## A série binomial

Um outro exemplo fundamental é fornecido pela função \(f(x) = (1+x)^{\alpha}\), em que \(\alpha\) é um expoente real arbitrário. Quando \(\alpha\) é um [inteiro](<../integers/>) não negativo, a função é um polinômio e a série de Maclaurin se reduz à expansão binomial de Newton. Para um expoente real geral, a situação é mais interessante, pois a série é infinita e sua convergência depende do módulo de \(x\). A diferenciação sucessiva fornece:

\[f^{(n)}(x) = \alpha (\alpha - 1) \cdots (\alpha - n + 1) (1+x)^{\alpha - n} \]

A avaliação na origem fornece os [coeficientes binomiais](<../binomial-coefficient/>) generalizados:

\[\binom{\alpha}{n} = \frac{\alpha (\alpha - 1) \cdots (\alpha - n + 1)}{n!} \]

A série de Maclaurin assume, portanto, a forma:

\[(1+x)^{\alpha} = \sum_{n=0}^{\infty} \binom{\alpha}{n} x^n \]

> Observe que se pode mostrar que ela converge para \((1+x)^{\alpha}\) no intervalo aberto \(|x| < 1\).

## Exemplo

Para apreciar a força prática do método, calculamos uma aproximação de \(\sin(10^{\circ})\). Argumentos trigonométricos devem primeiro ser expressos em radianos, então escrevemos

\[10^{\circ} = \frac{\pi}{180} \cdot 10 = \frac{\pi}{18} \]

O valor \(\pi/18\) é aproximadamente 0,1745, que é pequeno o suficiente para se esperar convergência rápida da série de Maclaurin. Truncando após o termo cúbico, obtemos:

\[\sin\!\left(\tfrac{\pi}{18}\right) \approx \frac{\pi}{18} - \frac{1}{3!} \left(\frac{\pi}{18}\right)^3 \]

Substituindo um valor suficientemente preciso de \(\pi\) e realizando a aritmética, o polinômio de Taylor de ordem três já fornece \(\sin(10^{\circ}) \approx 0,173648\), em concordância com o valor verdadeiro até a quinta casa decimal.

## Escolha do centro

Um aspecto essencial do método diz respeito à escolha do centro \(a\) da expansão. A escolha é restringida por três requisitos que devem ser equilibrados entre si:

  * a função deve ser analítica em \(a.\)
  * o valor \(f(a)\) e as derivadas \(f^{(n)}(a)\) devem ser calculáveis em forma fechada.
  * a distância \(|x - a|\) deve ser pequena o suficiente para estar dentro do raio de convergência e garantir o decaimento rápido dos termos.


Para ilustrar esse ponto, suponha que desejamos calcular \(\sqrt{2}\) por meio da série de Taylor de \(f(x) = \sqrt{x}\). O candidato \(a = 0\) é excluído, porque \(\sqrt{x}\) não é analítica na origem: uma série em potências não negativas de \(x\) forçaria a função a estar definida para argumentos negativos, o que é impossível.

A escolha \(a = 1\) fornece derivadas convergentes, mas a distância \(|2 - 1| = 1\) coincide com o raio de convergência e a série converge extremamente devagar. A escolha \(a = 2\) é circular, pois calcular \(f(2)\) é exatamente o problema que desejamos resolver. Um compromisso é \(a = 9/4\), porque \(\sqrt{9/4} = 3/2\) é racional, a distância \(|2 - 9/4| = 1/4\) é pequena e as derivadas podem ser avaliadas explicitamente. Com essa escolha, as somas parciais da série de Taylor convergem para \(\sqrt{2}\) a uma taxa satisfatória, e alguns termos bastam para obter precisão de cinco dígitos.

O resultado dessa construção é que \(\sqrt{2} \approx 1,41421\), já alcançado pelo polinômio de Taylor de ordem quatro centrado em \(9/4\).

## Funções suaves que não são analíticas

É natural se perguntar se a diferenciabilidade infinita, por si só, é suficiente para garantir que uma função coincida com a soma de sua série de Taylor. A resposta é negativa, e o contraexemplo padrão é a função:

\[f(x) = \begin{cases} e^{-1/x^2} & \text{se } x \neq 0 \\\\[6pt] 0 & \text{se } x = 0\end{cases} \]

Um cálculo direto, baseado no fato de que as exponenciais decaem mais rápido do que qualquer crescimento polinomial, mostra que todas as derivadas de \(f\) na origem são iguais a zero. Consequentemente, a série de Maclaurin de \(f\) é identicamente nula,

\[\sum_{n=0}^{\infty} \frac{f^{(n)}(0)}{n!} x^n = 0 \]

No entanto, a própria função assume valores estritamente positivos para todo \(x \neq 0\). A série de Taylor existe, converge em toda parte, mas não representa a função, exceto no único ponto \(x = 0\). Esse fenômeno esclarece mais uma vez que a analiticidade é uma propriedade mais forte do que a regularidade \(C^{\infty}\), e que o resto de Lagrange não pode ser ignorado.

## Aplicações

O alcance das aplicações das séries de Taylor vai muito além da avaliação numérica de funções. Três classes de problemas merecem ser mencionadas, ao menos brevemente.

A primeira diz respeito ao cálculo de [limites de formas indeterminadas](<../indeterminate-forms/>). Substituir cada fator de uma expressão por um polinômio de Taylor de ordem adequada frequentemente revela o comportamento dominante e resolve indeterminações do tipo \(0/0\) sem recorrer a aplicações repetidas da regra de l'Hôpital. Por exemplo, o conhecido limite \(\lim_{x \to 0} (\sin x)/x = 1\) decorre imediatamente da série de Maclaurin do seno, pois \((\sin x)/x = 1 - x^2/6 + O(x^4)\) tende a 1 quando \(x \to 0\).

A segunda classe diz respeito à integração de funções cujas primitivas não podem ser expressas em termos elementares. As seguintes [integrais](<../integrals/>) não têm representação em forma fechada:

\[\int e^{-x^2}\, dx \qquad \text{e} \qquad \int \frac{\sin x}{x}\, dx \]

Seus integrandos admitem séries de Maclaurin que podem ser integradas termo a termo, produzindo representações em série das primitivas que são perfeitamente adequadas para avaliação numérica.

A terceira classe diz respeito à resolução de equações diferenciais por métodos de séries. Buscar uma solução na forma de uma série de potências e substituir na equação produz uma relação de recorrência para os coeficientes, que em muitos casos pode ser resolvida explicitamente. Várias funções especiais da física matemática, incluindo as funções de Bessel e de Legendre, são mais naturalmente definidas dessa maneira.

> Encerramos com uma observação de natureza mais conceitual. A construção da série de Taylor mostra que todo o comportamento global de uma função analítica está codificado na sequência de suas derivadas em um único ponto. Essa rigidez é uma das características definidoras da categoria analítica e não tem contrapartida entre as funções suaves, em que os dados locais e o comportamento global são, em grande medida, independentes. A mesma rigidez reaparece, de forma ainda mais marcante, na teoria das funções holomorfas de uma variável complexa, em que conduz ao princípio da continuação analítica e ao célebre teorema da identidade. A série de Taylor de variável real apresentada aqui é a face elementar de um fenômeno que permeia grandes porções da análise moderna.

Conceito

A estrutura do verbete é mostrada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Especialista

3

Requer

0

Habilita

Os seguintes conceitos, [Derivadas](https://algebrica.org/derivatives/), [Limites](https://algebrica.org/limits/), [Séries de potências](https://algebrica.org/power-series/), são exigidos como pré-requisitos para este verbete.
