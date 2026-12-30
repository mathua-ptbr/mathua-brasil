> Conteúdo adaptado de [Algebrica](https://algebrica.org/the-washer-method/), CC BY-NC 4.0

## Regiões planas separadas do eixo de revolução

O método dos anéis é usado para calcular o volume de um sólido de revolução que contém uma cavidade. Antes de apresentar o procedimento e as fórmulas, porém, precisamos fazer uma observação preliminar.

Se você teve a paciência de chegar até aqui, há de concordar que as integrais não são meramente ferramentas analíticas criadas para dificultar a vida dos estudantes. Sua utilidade geométrica é clara e longe de ser desprezível. Também devemos admitir que os tipos de integrais considerados até agora são menos assustadores do que o início desta seção sugeria. Isso não os torna objetos intrinsecamente amigáveis. Significa apenas que os tópicos abordados até aqui nos trataram com certa cortesia, a qual, como veremos, rapidamente se esgotará à medida que avançarmos.

Quando introduzimos as integrais definidas, aprendemos que elas medem a área com sinal entre uma curva \(\gamma\) e o eixo \(x\). Regiões acima do eixo \(x\) contribuem positivamente, enquanto regiões abaixo dele contribuem negativamente.

À medida que a discussão prosseguiu, vimos que as integrais também podem ser usadas para calcular volumes, especialmente os de sólidos obtidos ao girar uma região plana \(R\) em torno do eixo \(x\). Uma maneira de determinar esse volume é o método dos discos. Em sua forma mais compacta, o método expressa o volume como a seguinte integral definida:

\[V = \int_a^b \pi \big(f(x)\big)^2 \ dx\]

Observe que girar a região plana em torno do eixo \(x\) produz um sólido sem cavidade. Seu volume é, portanto, relativamente simples de calcular.


![IMG. 1](/diagrams/algebrica/the-disk-method-1.svg)

A figura mostra o gráfico de uma única função \(f(x).\) Juntamente com o eixo \(x\), ela delimita uma região \(R\) situada inteiramente acima do eixo.

Como a situação mudaria se outra curva \(g(x)\) estivesse entre o eixo \(x\) e o gráfico de \(f(x)?\) Suponha que \(f\) e \(g\) sejam contínuas em \([a,b],\) e que \(0 \lt g(x) \lt f(x)\) para todo \(x\) nesse intervalo.

![IMG. 2](/diagrams/algebrica/the-washer-method-1.svg)


Nesse caso também as duas curvas delimitam uma região plana \(R\) semelhante à mostrada na primeira figura. Uma diferença é imediatamente evidente. Como \(g(x)>0,\) a região \(R\) está separada do eixo \(x\). Girá-la em torno desse mesmo eixo produz, portanto, um sólido oco cujo perfil externo é determinado por \(f(x)\) e cujo perfil interno é determinado por \(g(x).\)


![IMG. 3](/diagrams/algebrica/the-washer-method-2.svg)


Em cada ponto \(x_0,\) um plano perpendicular ao eixo \(x\) corta \(S\) em um anel delimitado por duas circunferências concêntricas. A circunferência externa tem raio \(f(x_0),\) e a circunferência interna tem raio \(g(x_0).\)

A área de um anel é a diferença entre as áreas dos discos de raios \(f(x)\) e \(g(x).\) Portanto:

\[A(x) = \pi(f(x))^2 - \pi(g(x))^2 = \pi\left[(f(x))^2 - (g(x))^2\right]\]

![IMG. 4](/diagrams/algebrica/the-washer-method-3.svg)

Tenha em mente que a diferença é tomada entre os quadrados dos dois raios, e não entre os próprios raios, porque estamos subtraindo áreas.

## Determinação do volume

Chegamos agora ao cerne do cálculo do volume. Primeiro, dividimos o intervalo \([a,b]\) em \(n\) subintervalos iguais de largura \(\Delta x = (b-a)/n,\) usando os pontos de partição:

\[a = x_0 < x_1 < \cdots < x_n = b\]

Podemos denotar um subintervalo típico por \([x_{k-1}, x_k]\) e escolher um ponto \(x_k^{*}\) dentro dele, no qual medir os dois raios.

Quando \(\Delta x\) é pequeno, a porção de \(S\) sobre \([x_{k-1},x_k]\) difere pouco de um sólido elementar. Mais precisamente, ela pode ser aproximada por um cilindro de raio \(f(x_k^{*})\) do qual foi removido um cilindro interno menor de raio \(g(x_k^{*}).\) Ambos os cilindros têm altura \(\Delta x.\) É fácil ver que o volume desse anel é simplesmente a diferença entre os volumes dos dois cilindros:

\[
\begin{align}
\Delta V_k &= \pi(f(x_k^{*}))^2\Delta x - \pi(g(x_k^{*}))^2\Delta x \\[6pt]
           &= \pi\left[(f(x_k^{*}))^2 - (g(x_k^{*}))^2\right]\Delta x
\end{align}
\]

Somando as contribuições de todas as porções obtidas a partir dos subintervalos individuais, obtemos uma aproximação do volume de \(S\):

\[V \approx \sum_{k=1}^{n} \pi\left[(f(x_k^{*}))^2 - (g(x_k^{*}))^2\right]\Delta x\]

O lado direito é uma soma de Riemann da função \(\pi(f^2 - g^2).\) Como \(f\) e \(g\) são contínuas em \([a,b],\) sua diferença \(f^2 - g^2\) também é contínua. Portanto o integrando é integrável à Riemann e a soma converge para a integral definida quando \(\Delta x \to 0.\)

À medida que \(n\) aumenta, as porções individuais tornam-se mais finas e aproximam melhor o perfil do sólido. Nesse caso o volume de \(S\) é:

\[V = \pi\int_a^b \left[f^2(x) - g^2(x)\right] \ dx\]


Pela linearidade da integral, também podemos escrever:

\[V = \pi \left[\int_a^b f^2(x) \ dx - \int_a^b g^2(x) \ dx\right]\]

Como na construção anterior, o termo envolvendo \(f(x)^2\) fornece o volume do sólido gerado pelo gráfico de \(f,\) enquanto o termo envolvendo \(g(x)^2\) fornece o volume da cavidade.

Quando \(g\) é nula, o anel degenera em um disco cheio e a fórmula se reduz à do método dos discos, que é um caso limite do método dos anéis.

- - -

Essa construção não exige que o eixo de revolução seja um eixo coordenado. A fórmula contém apenas os dois raios do anel, de modo que seus comprimentos precisam ser medidos apenas a partir do eixo de revolução real, e não, por exemplo, a partir do eixo \(x\). No caso simples de rotação em torno de uma reta horizontal \(y = c\) com \(c \leq g(x) \leq f(x),\) o raio externo do anel é \(f(x) - c\) e o raio interno é \(g(x) - c.\) O volume pode, portanto, ser escrito como:

\[V = \pi\int_a^b \left[(f(x)-c)^2 - (g(x)-c)^2\right] \ dx\]

Quando, em vez disso, o eixo está acima de \(f\) e \(g\), isto é, \(g(x) \leq f(x) \leq c,\) as distâncias são medidas na direção oposta e os dois raios tornam-se \(c - g(x)\) e \(c - f(x).\) Nesse caso é como se \(f\) e \(g\) estivessem trocadas, de modo que \(g\) fornece o raio externo e \(f\) o interno. O volume deve, portanto, ser reescrito como na fórmula a seguir:

\[V = \pi\int_a^b \left[(c-g(x))^2 - (c-f(x))^2\right] \ dx\]

Quando a rotação ocorre em torno do eixo \(y\), os papéis das duas variáveis se invertem e a região deve ser descrita na forma \(0 \leq q(y) \leq x \leq p(y)\) para \(y \in [a,b].\) Nesse caso o volume é determinado por:

\[V = \pi\int_a^b \left[(p(y))^2 - (q(y))^2\right] \ dy\]

Para uma reta vertical genérica \(x = c,\) os raios devem, em vez disso, ser medidos a partir dessa reta. Se \(c \leq q(y) \leq p(y),\) o volume é:

\[V = \pi\int_a^b \left[(p(y)-c)^2 - (q(y)-c)^2\right] \ dy\]

Se, em vez disso, \(q(y) \leq p(y) \leq c,\) o raio externo é \(c-q(y)\) e o interno é \(c-p(y),\) de modo que o volume é:

\[V = \pi\int_a^b \left[(c-q(y))^2 - (c-p(y))^2\right] \ dy\]

O princípio subjacente é muito semelhante ao da rotação em torno do eixo \(x\). Embora esses procedimentos possam agora parecer quase mecânicos, você deve permanecer atento para evitar erros simples ao resolver exercícios. É perfeitamente possível escolher o método correto e ainda assim cometer um erro nos detalhes, e em uma prova até mesmo um pequeno deslize pode ser fatal.

## Exemplo 1

Vamos agora resolver alguns exemplos típicos, calculando o volume do sólido gerado ao girar a região entre a reta \(y = x\) e a parábola \(y = x^2\) em torno do eixo \(x\).

As duas curvas se encontram quando \(x = x^2,\) isto é, em \(x = 0\) e \(x = 1,\) e no intervalo \([0,1]\) temos \(x^2 \leq x.\) Assim, \(f(x)=x\) fornece o raio externo, enquanto \(g(x)=x^2\) fornece o raio interno.

![Img. 3](/diagrams/algebrica/the-washer-method-4.svg)

Usando a fórmula do anel, obtemos

\[V = \pi\int_0^1 \left[x^2 - (x^2)^2\right] \ dx = \pi\int_0^1 \left(x^2 - x^4\right) \ dx\]

Como observado acima, a linearidade nos permite separar a integral em dois termos e calculá-los separadamente. O cálculo resultante é direto, e seus passos são mostrados a seguir.

\[
\begin{align}
V &= \pi\left[\frac{x^3}{3} - \frac{x^5}{5}\right]_0^1 \\[6pt]
  &= \pi\left(\frac{1}{3} - \frac{1}{5}\right) \\[6pt]
  &= \pi \cdot \frac{5-3}{15} \\[6pt]
  &= \frac{2\pi}{15}
\end{align}
\]

O sólido gerado ao girar a região entre \(y = x\) e \(y = x^2\) em torno do eixo \(x\) tem, portanto, volume exatamente \(2\pi/15.\)

## Exemplo 2

Vamos agora considerar a mesma região do exemplo anterior, mas girá-la em torno da reta \(y = -1.\) Essa rotação obviamente produz um sólido diferente do obtido no Exemplo 1, com uma cavidade que agora atravessa todo o seu comprimento. Observe que as duas curvas estão acima da reta \(y = -1,\) de modo que as distâncias são medidas para cima. O raio externo é, portanto, dado pela distância entre o eixo e a curva mais distante, isto é, a reta \(y = x\):

\[f(x) - c = x - (-1) = x+1\]

Aplicando o mesmo procedimento à parábola, obtemos o raio interno:

\[g(x) - c = x^2 - (-1) = x^2+1\]

O volume é calculado substituindo os dois raios na fórmula:

\[V = \pi\int_0^1 \left[(x+1)^2 - (x^2+1)^2\right] \ dx\]

Expandindo os quadrados, obtemos, sem dificuldade, um polinômio de quarto grau dentro do sinal de integral:

\[
\begin{align}
(x+1)^2 - (x^2+1)^2 &= x^2 + 2x + 1 - x^4 - 2x^2 - 1 \\[6pt]
                    &= -x^4 - x^2 + 2x
\end{align}
\]

Isso é sempre uma boa notícia, já que a integral de um polinômio é o tipo mais simples de integral que você pode encontrar. Não se acostume demais com esses casos, porém. Na prática, você quase sempre encontrará integrais bem menos amigáveis, que dificilmente o farão sorrir. Para nossos propósitos atuais, podemos aproveitar nossa boa sorte enquanto ela dura e obter:

\[
\begin{align}
V &= \pi\int_0^1 \left(-x^4 - x^2 + 2x\right) \ dx \\[6pt]
  &= \pi\left[-\frac{x^5}{5} - \frac{x^3}{3} + x^2\right]_0^1 \\[6pt]
  &= \pi\left(-\frac{1}{5} - \frac{1}{3} + 1\right) \\[6pt]
  &= \pi \cdot \frac{-3-5+15}{15} \\[6pt]
  &= \frac{7\pi}{15}
\end{align}
\]

Observe um ponto interessante e não totalmente óbvio. O volume \(7\pi/15\) é maior que o volume \(2\pi/15\) encontrado no Exemplo 1. Como isso pode acontecer se as mesmas curvas definem a região nos dois casos? A razão está na geometria elementar, e é perfeitamente natural não perceber isso de imediato. A matemática pode fazer um fato simples parecer complicado até que o examinemos mais de perto. Afastar a região do eixo faz com que cada ponto trace uma circunferência de raio maior e, portanto, produza um volume maior.


## Exemplo 3

Terminamos com um exemplo clássico. Considere uma esfera de raio \(R\) da qual se forma um anel ao perfurar um furo cilíndrico de raio \(a\) ao longo de um diâmetro, com \(0<a<R.\) Vamos calcular o volume do sólido restante.

Nossa esfera é o sólido gerado ao girar um semicírculo \(y = \sqrt{R^2-x^2},\) enquanto o furo é gerado ao girar a reta horizontal \(y = a.\) Como nos casos anteriores, o sólido restante é, portanto, gerado pela região entre as duas curvas, com raio externo \(f(x) = \sqrt{R^2-x^2}\) e raio interno \(g(x) = a.\)

Os limites de integração são as abscissas nas quais as duas curvas se encontram, então no nosso caso \(x = \pm\sqrt{R^2-a^2}\). Definimos \(c = \sqrt{R^2-a^2},\) e obtemos:

\[V = \pi\int_{-c}^{c} \left[(R^2-x^2) - a^2\right] \ dx\]

Como \(R^2 - a^2 = c^2,\) podemos reescrever tudo em termos de \(c\):

\[V = \pi\int_{-c}^{c} \left(c^2 - x^2\right) \ dx\]

Por uma feliz coincidência, a função dentro do sinal de integral é par (simétrica em relação ao eixo \(y\)), de modo que a integral no intervalo \([-c,c]\) é exatamente o dobro da integral em \([0,c]\) e é facilmente calculada como:

\[
\begin{align}
V &= 2\pi\int_{0}^{c} \left(c^2 - x^2\right) \ dx \\[6pt]
  &= 2\pi\left[c^2x - \frac{x^3}{3}\right]_0^{c} \\[6pt]
  &= 2\pi\left(c^3 - \frac{c^3}{3}\right) \\[6pt]
  &= \frac{4\pi c^3}{3}
\end{align}
\]

Quando substituímos o valor original de \(c,\) o volume resultante é:

\[V = \frac{4\pi}{3}\left(R^2-a^2\right)^{3/2}\]

O resultado também pode ser reescrito em termos da altura \(h\) do anel restante, isto é, a distância entre as duas circunferências que delimitam as aberturas do furo. Como \(h = 2c,\) substituindo \(c = h/2\) obtemos:

\[V = \frac{4\pi}{3}\left(\frac{h}{2}\right)^3 = \frac{\pi h^3}{6}\]

Como se pode ver, o volume do anel depende apenas de sua altura, e não do raio da esfera original, de modo que dois anéis de mesma altura têm o mesmo volume, mesmo que sejam obtidos de esferas de tamanhos muito diferentes.

## Algumas considerações finais

Até aqui, nosso tratamento considerou apenas a condição \(g(x) \leq f(x),\) que deve valer em todo o \([a,b].\) Nas aplicações, porém, podem surgir situações menos amigáveis. Se as duas curvas se intersectam em \(x=c,\) divida o intervalo em \([a,c]\) e \([c,b]\) e escreva uma integral separada sobre cada subintervalo, seguindo o mesmo princípio usado para determinar áreas.

A escolha do método para determinar o volume de um sólido de revolução depende principalmente da posição do eixo em relação à região e da variável usada para descrever a região. Quando o eixo de revolução faz parte da fronteira, a rotação produz um sólido sem cavidade central, de modo que se aplica o método dos discos.

Quando uma região naturalmente descrita em termos de \(x\) é girada em torno de um eixo vertical, ou uma região naturalmente descrita em termos de \(y\) é girada em torno de um eixo horizontal, o método dos anéis exige que as curvas de fronteira sejam reescritas em termos da outra variável.

Por fim, quando as seções transversais perpendiculares ao eixo não são anéis, a fórmula dos anéis não se aplica. Nesse caso, deve-se usar o método geral das seções transversais, que requer apenas a área \(A(x)\) de cada seção.
