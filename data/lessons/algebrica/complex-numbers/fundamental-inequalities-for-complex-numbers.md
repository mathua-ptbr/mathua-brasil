# Desigualdades Fundamentais para Números Complexos


## Introdução

Uma característica que define o corpo \( \mathbb{C} \) é a ausência de uma ordem total compatível com suas operações aritméticas. Como foi estabelecido na discussão sobre números complexos, nenhuma relação \( \leq \) pode ser definida em \( \mathbb{C} \) de modo que se comporte de maneira consistente com a adição e a multiplicação. Afirmações como \( z_1 < z_2 \) são, portanto, desprovidas de sentido para números complexos arbitrários, e as técnicas de comparação disponíveis em \( \mathbb{R} \) não se transferem para o contexto complexo.

O que sobrevive, e o que torna possível uma teoria quantitativa, é o módulo \( |z| \). Ele associa a cada número complexo um valor real não negativo e, por meio dele, pode-se comparar tamanhos, estimar distâncias e limitar somas e produtos. As desigualdades aqui reunidas formam o conjunto básico de ferramentas para essas comparações. Elas aparecem repetidamente na análise de sequências complexas, na convergência de séries de termos complexos e na descrição geométrica de regiões do plano definidas por condições analíticas.

> A exposição que se segue parte das estimativas mais simples, aquelas relativas às componentes real e imaginária, avança em direção à desigualdade triangular e suas consequências, e conclui com a desigualdade de Cauchy-Schwarz, que oferece uma perspectiva unificadora sobre as demais.

## Desigualdades envolvendo as partes real e imaginária

Seja \( z = a + bi \) um número complexo, com \( a = \mathrm{Re}(z) \) e \( b = \mathrm{Im}(z) \). O módulo é definido por \( |z| = \sqrt{a^2 + b^2} \), e dessa definição decorrem três desigualdades elementares que comparam o módulo com os valores absolutos das componentes.

A primeira afirma que o valor absoluto de qualquer das partes não pode exceder o módulo:

\[
|\mathrm{Re}(z)| \leq |z|, \qquad |\mathrm{Im}(z)| \leq |z|
\]

A demonstração é imediata. Como \( a^2 \leq a^2 + b^2 \), extraindo as raízes quadradas obtém-se \( |a| \leq \sqrt{a^2 + b^2} = |z| \), e o argumento correspondente se aplica a \( b \). A igualdade para a parte real vale precisamente quando \( b = 0 \), isto é, quando \( z \) é real. Analogamente, a igualdade para a parte imaginária vale exatamente quando \( a = 0 \), ou seja, quando \( z \) é puramente imaginário.

Geometricamente, este é o enunciado de que a projeção de um vetor sobre qualquer um dos eixos coordenados não pode ser maior que o próprio vetor. As projeções tornam-se iguais ao comprimento original apenas no caso degenerado em que o vetor já está alinhado com o eixo.


A segunda desigualdade inverte a comparação e fornece um limite superior para o módulo em termos de suas componentes:

\[
|z| \leq |\mathrm{Re}(z)| + |\mathrm{Im}(z)|
\]

Esse limite decorre da identidade algébrica \( (|a| + |b|)^2 = a^2 + 2|a|\\,|b| + b^2 \), na qual o termo cruzado é não negativo. Logo, tem-se \( a^2 + b^2 \leq (|a| + |b|)^2 \), e extraindo as raízes quadradas obtém-se a afirmação. A igualdade ocorre quando \( |a|\\,|b| = 0 \), ou seja, quando ao menos uma das componentes se anula.

Essas três desigualdades permitem converter limites sobre \( |z| \) em limites sobre as componentes, e vice-versa.

## Desigualdade triangular

A desigualdade mais importante na aritmética dos números complexos é a desigualdade triangular, que afirma que o módulo de uma soma é limitado pela soma dos módulos. Para quaisquer \( z_1, z_2 \in \mathbb{C} \) vale a seguinte relação.

\[
|z_1 + z_2| \leq |z_1| + |z_2|
\]

A demonstração baseia-se na identidade \( |z|^2 = z\\,\overline{z} \), que converte cálculos de módulo em manipulações algébricas de conjugados. Expandindo o quadrado do módulo da soma, obtém-se o seguinte.

\[
\begin{align}
|z_1 + z_2|^2 &= (z_1 + z_2)\\,\overline{(z_1 + z_2)} \\\\[6pt]
              &= (z_1 + z_2)(\overline{z_1} + \overline{z_2}) \\\\[6pt]
              &= |z_1|^2 + z_1 \overline{z_2} + \overline{z_1} z_2 + |z_2|^2
\end{align}
\]

Os dois termos centrais são conjugados complexos um do outro, de modo que sua soma é um número real igual ao dobro da parte real de qualquer um deles:

\[
z_1 \overline{z_2} + \overline{z_1} z_2 = 2\\,\mathrm{Re}(z_1 \overline{z_2})
\]

Pela desigualdade sobre as partes reais estabelecida na seção anterior, tem-se \( \mathrm{Re}(z_1 \overline{z_2}) \leq |z_1 \overline{z_2}| = |z_1|\\,|z_2| \). Substituindo esse limite, obtém-se a seguinte estimativa.

\[
|z_1 + z_2|^2 \leq |z_1|^2 + 2|z_1|\\,|z_2| + |z_2|^2 = (|z_1| + |z_2|)^2
\]

Extraindo as raízes quadradas, sendo ambos os lados não negativos, conclui-se o argumento.


A igualdade na desigualdade triangular vale precisamente quando \( \mathrm{Re}(z_1 \overline{z_2}) = |z_1 \overline{z_2}| \), o que ocorre se e somente se \( z_1 \overline{z_2} \) é um número real não negativo. Geometricamente, essa condição significa que \( z_1 \) e \( z_2 \) estão sobre a mesma semirreta com origem no ponto inicial, ou que um dos dois se anula. Em todas as outras configurações a desigualdade é estrita.

O conteúdo geométrico é transparente. Interpretando \( z_1 \) e \( z_2 \) como vetores no plano, a soma \( z_1 + z_2 \) é a diagonal do paralelogramo cujos lados são os dois vetores. A diagonal não pode exceder a soma dos comprimentos dos lados, e as duas coincidem apenas quando o paralelogramo degenera em um segmento, isto é, quando os vetores são paralelos e apontam na mesma direção.


Um corolário útil aplica-se às diferenças. Substituindo \( z_2 \) por \( -z_2 \), e observando que \( |-z_2| = |z_2| \), obtém-se o seguinte.

\[
|z_1 - z_2| \leq |z_1| + |z_2|
\]

Essa estimativa tem interpretação direta como um limite para a distância entre dois pontos do plano complexo: a distância de \( z_1 \) a \( z_2 \) não pode exceder a soma das distâncias dos dois pontos à origem.

## Desigualdade triangular reversa

A desigualdade triangular tem um resultado companheiro, frequentemente chamado de desigualdade triangular reversa, que fornece um limite inferior para o módulo de uma diferença. Para quaisquer \( z_1, z_2 \in \mathbb{C} \) tem-se o seguinte.

\[
\bigl|\\,|z_1| - |z_2|\\,\bigr| \leq |z_1 - z_2|
\]

A dedução apoia-se em uma reescrita simples. Partindo da identidade \( z_1 = (z_1 - z_2) + z_2 \) e aplicando a desigualdade triangular ao lado direito, obtém-se:

\[
|z_1| \leq |z_1 - z_2| + |z_2|
\]

Reorganizando, obtém-se \( |z_1| - |z_2| \leq |z_1 - z_2| \). Trocando os papéis de \( z_1 \) e \( z_2 \), e usando \( |z_2 - z_1| = |z_1 - z_2| \), produz-se a estimativa simétrica \( |z_2| - |z_1| \leq |z_1 - z_2| \). Combinando as duas desigualdades, obtém-se o limite desejado para o valor absoluto da diferença dos módulos.

A igualdade vale, como na desigualdade triangular direta, quando \( z_1 \) e \( z_2 \) estão sobre a mesma semirreta com origem no ponto inicial.


A desigualdade triangular reversa tem uma consequência analítica importante. Vista como uma aplicação \( |\\,\cdot\\,| : \mathbb{C} \to \mathbb{R} \), o módulo é uma função Lipschitz com constante 1. A desigualdade diz exatamente que a variação do módulo não é maior que a distância entre os dois pontos. Como consequência, o módulo é uniformemente contínuo em \( \mathbb{C} \), uma propriedade rotineiramente invocada na análise de sequências, séries e limites de expressões com valores complexos.

> A continuidade de Lipschitz com constante 1 é uma forma forte de continuidade uniforme. Ela garante que variações arbitrariamente pequenas de \( z \) produzem variações de \( |z| \) que não são maiores em magnitude que a variação do próprio \( z \).

## Desigualdade triangular generalizada

A desigualdade triangular estende-se a somas finitas de comprimento arbitrário. Para qualquer \( n \geq 1 \) e quaisquer números complexos \( z_1, z_2, \ldots, z_n \), tem-se o seguinte.

\[
\left|\\, \sum_{k=1}^{n} z_k \\,\right| \leq \sum_{k=1}^{n} |z_k|
\]

A demonstração procede por indução sobre \( n \). O caso \( n = 1 \) é trivial, pois ambos os lados se reduzem a \( |z_1| \), e o caso \( n = 2 \) é precisamente a desigualdade triangular original. Suponha que o limite valha para algum \( n \geq 2 \). Escrevendo a soma de \( n + 1 \) termos como a soma de dois números complexos, um formado pelas primeiras \( n \) parcelas e outro formado pela última, a desigualdade triangular fornece:

\[
\left|\\, \sum_{k=1}^{n+1} z_k \\,\right| = \left|\\, \sum_{k=1}^{n} z_k + z_{n+1} \\,\right| \leq \left|\\, \sum_{k=1}^{n} z_k \\,\right| + |z_{n+1}|
\]

Aplicando a hipótese de indução ao primeiro termo do lado direito, obtém-se:

\[
\left|\\, \sum_{k=1}^{n+1} z_k \\,\right| \leq \sum_{k=1}^{n} |z_k| + |z_{n+1}| = \sum_{k=1}^{n+1} |z_k|
\]

A estimativa, portanto, vale no passo \( n + 1 \), o que conclui a indução.


A igualdade exige mais atenção do que no caso de dois termos. Ela vale se e somente se todas as parcelas não nulas estão sobre uma única semirreta com origem no ponto inicial, isto é, se existe um vetor unitário fixo \( e^{i\alpha} \) e números reais não negativos \( r_1, r_2, \ldots, r_n \) tais que \( z_k = r_k e^{i\alpha} \) para todo \( k \). Sob essa condição, a soma é ela própria um múltiplo não negativo de \( e^{i\alpha} \), e seu módulo é igual à soma dos módulos individuais.

A desigualdade triangular generalizada é o fundamento sobre o qual se constrói a teoria das séries de termos complexos. A noção de convergência absoluta, em particular, depende dessa estimativa, pois ela permite controlar o módulo das somas parciais por somas parciais de módulos, que são reais e não negativas.

## Desigualdade de Cauchy-Schwarz

A desigualdade de Cauchy-Schwarz é um refinamento quantitativo que relaciona somas de produtos de números complexos com somas de seus módulos ao quadrado. Em sua forma finita, para quaisquer números complexos \( a_1, \ldots, a_n \) e \( b_1, \ldots, b_n \) tem-se o seguinte.

\[
\left|\\, \sum_{k=1}^{n} a_k \overline{b_k} \\,\right|^2 \leq \left( \sum_{k=1}^{n} |a_k|^2 \right) \left( \sum_{k=1}^{n} |b_k|^2 \right)
\]

Uma dedução padrão considera, para um parâmetro complexo arbitrário \( t \), a quantidade não negativa:

\[
P(t) = \sum_{k=1}^{n} |a_k - t b_k|^2
\]

Definindo \( \sigma = \sum_{k=1}^{n} a_k \overline{b_k} \) e expandindo os módulos ao quadrado, obtém-se o seguinte.

\[
\begin{align}
P(t) &= \sum_{k=1}^{n} (a_k - t b_k)(\overline{a_k} - \overline{t}\\,\overline{b_k}) \\\\[6pt]
     &= \sum_{k=1}^{n} |a_k|^2 - t\\,\overline{\sigma} - \overline{t}\\,\sigma + |t|^2 \sum_{k=1}^{n} |b_k|^2
\end{align}
\]

Se \( \sum_{k=1}^{n} |b_k|^2 = 0 \), então todo \( b_k \) se anula e a desigualdade vale trivialmente. Em todos os outros casos, a escolha \( t = \sigma / \sum_{k=1}^{n} |b_k|^2 \) minimiza \( P(t) \) e, substituindo esse valor, obtém-se a seguinte estimativa.

\[
0 \leq P(t) = \sum_{k=1}^{n} |a_k|^2 - \frac{|\sigma|^2}{\sum_{k=1}^{n} |b_k|^2}
\]

Reorganizando a última desigualdade, produz-se o limite:

\[
|\sigma|^2 \leq \left( \sum_{k=1}^{n} |a_k|^2 \right) \left( \sum_{k=1}^{n} |b_k|^2 \right)
\]

que é exatamente a desigualdade de Cauchy-Schwarz.


A igualdade vale quando \( P(t) = 0 \) para algum valor de \( t \), o que significa que \( a_k = t b_k \) para todo índice \( k \). Em outras palavras, a igualdade ocorre precisamente quando as listas \( (a_1, \ldots, a_n) \) e \( (b_1, \ldots, b_n) \) são proporcionais em \( \mathbb{C}^n \).

> A desigualdade leva o nome de Augustin-Louis Cauchy, que estabeleceu a versão para números reais, e de Hermann Schwarz, que posteriormente a estendeu para espaços com produto interno. O caso complexo de dimensão finita aqui apresentado é o passo intermediário natural entre as duas formulações.

O papel da desigualdade de Cauchy-Schwarz estende-se muito além do contexto presente. Na teoria dos espaços com produto interno, dos quais \( \mathbb{C}^n \) é o exemplo prototípico de dimensão finita, a desigualdade torna-se a estimativa fundamental da qual decorrem a noção geométrica de ângulo, a identidade do paralelogramo e toda a estrutura de ortogonalidade.

## Exemplos e aplicações

Uma primeira ilustração diz respeito ao uso das desigualdades elementares sobre as componentes. Suponha que \( z = a + bi \) satisfaça \( |z| \leq 5 \). A estimativa \( |a| \leq |z| \) fornece \( -5 \leq a \leq 5 \), e o limite correspondente para \( b \) mostra que o ponto \( z \) está contido no quadrado de lado 10 centrado na origem. Reciprocamente, se \( |a| \leq 3 \) e \( |b| \leq 4 \), a desigualdade \( |z| \leq |a| + |b| \) fornece o limite frouxo \( |z| \leq 7 \). A estimativa mais precisa \( |z| \leq \sqrt{9 + 16} = 5 \) exige o cálculo pitagórico completo, mas produz um resultado mais justo.


Uma segunda aplicação diz respeito à localização das raízes de polinômios. Considere um polinômio mônico de grau \( n \):

\[
p(z) = z^n + a_{n-1} z^{n-1} + \cdots + a_1 z + a_0
\]

Suponha que \( z_0 \in \mathbb{C} \) seja uma raiz de \( p \), de modo que \( z_0^n = -a_{n-1} z_0^{n-1} - \cdots - a_0 \). Aplicando a desigualdade triangular generalizada ao lado direito, obtém-se o seguinte limite.

\[
|z_0|^n \leq \sum_{k=0}^{n-1} |a_k| \cdot |z_0|^k
\]

Definindo \( M = \max_{0 \leq k \leq n-1} |a_k| \) e supondo \( |z_0| > 1 \), o lado direito admite o limite superior \( M \cdot \frac{|z_0|^n - 1}{|z_0| - 1} \leq M \cdot \frac{|z_0|^n}{|z_0| - 1} \), do qual se deduz a desigualdade \( |z_0| - 1 \leq M \). Consequentemente, toda raiz de \( p \) satisfaz a seguinte estimativa.

\[
|z_0| \leq 1 + M
\]

Este é um limite clássico, devido a Cauchy, que afirma que todas as raízes complexas de um polinômio mônico estão contidas em um disco fechado cujo raio é determinado pelo maior coeficiente. O argumento é curto, mas combina a desigualdade triangular com a série geométrica e ilustra como as estimativas básicas fornecem informação estrutural substancial sobre equações polinomiais.


Uma terceira aplicação usa diretamente a desigualdade de Cauchy-Schwarz. Dados números complexos \( z_1, \ldots, z_n \), escolhendo \( a_k = z_k \) e \( b_k = 1 \) na desigualdade, obtém-se o seguinte.

\[
\left|\\, \sum_{k=1}^{n} z_k \\,\right|^2 \leq n \sum_{k=1}^{n} |z_k|^2
\]

Essa estimativa compara o módulo ao quadrado de uma soma de \( n \) termos com a soma dos módulos ao quadrado, ponderada pelo número de parcelas. Diferentemente da desigualdade triangular generalizada, que envolve a soma linear dos módulos, o limite do lado direito depende da média quadrática dos \( |z_k| \) e cresce apenas como \( \sqrt{n} \) quando os módulos permanecem uniformemente limitados. Esse comportamento mais preciso é uma das razões pelas quais a desigualdade de Cauchy-Schwarz desempenha um papel central na análise de somas ortogonais e na convergência de expansões de Fourier.
