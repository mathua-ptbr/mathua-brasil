# Integração por partes


## O método de integração por partes

O método de integração por partes permite reescrever a integral do produto de duas funções em uma forma mais conveniente. Para integrais indefinidas, a fórmula é:

\[
\int f(x)g'(x)\, dx = f(x)g(x) - \int f'(x)g(x)\, dx + c
\]

Para integrais definidas, a fórmula se estende como:

\[
\int_a^b f(x)g'(x)\, dx = \Big[f(x)g(x)\Big]_a^b - \int_a^b f'(x)g(x)\, dx
\]

onde \( \Big[f(x)g(x)\Big]_a^b = f(b)g(b) - f(a)g(a) \) é o termo de fronteira, que deve ser calculado.

Em ambos os casos, supõe-se que \( f \) e \( g \) são diferenciáveis no intervalo de integração. O método é conceitualmente simples, mas exige prática para identificar qual função deve ser derivada e qual deve ser integrada, a fim de simplificar a expressão.

> Em alguns casos, a integração por partes deve ser aplicada mais de uma vez para calcular completamente a integral. Deve-se proceder com cuidado, pois aplicações repetidas podem aumentar o comprimento do cálculo e tornar erros de sinal mais prováveis.

## Dedução da fórmula

A fórmula de integração por partes decorre diretamente da regra do produto para derivadas. Comece por:

\[
\frac{d}{dx}\big(f(x)g(x)\big) = f'(x)g(x) + f(x)g'(x)
\]

Integrando ambos os lados em relação a \( x \):

\[
\int \frac{d}{dx}\big(f(x)g(x)\big)\,dx = \int f'(x)g(x)\,dx + \int f(x)g'(x)\,dx
\]

O lado esquerdo é a integral de uma derivada, que retorna a função original 
a menos de uma constante:

\[
f(x)g(x) = \int f'(x)g(x)\,dx + \int f(x)g'(x)\,dx
\]

Reorganizando para isolar a segunda integral no lado esquerdo:

\[
\int f(x)g'(x)\,dx = f(x)g(x) \,\, - \int f'(x)g(x)\,dx + c
\]

Esta é a fórmula de integração por partes. Na notação compacta \( u = f(x) \), \( dv = g'(x)\,dx \), ela assume a forma familiar:

\[
\int u\,dv = uv \,\, - \int v\,du
\]


![O retângulo tem área igual à sua base multiplicada pela sua altura. A curva o divide em duas regiões cujas áreas correspondem às duas integrais na fórmula de integração por partes.](/diagrams/algebrica/integration-by-parts-1.svg)

> Na prática, a integração por partes é útil quando derivar um dos fatores o torna mais simples, enquanto o outro ainda pode ser integrado sem dificuldade. O método frequentemente transforma uma expressão complicada em algo mais manejável e, em muitos problemas, pode ser aplicado repetidamente até que a integral seja reduzida a uma forma padrão.

## Como escolher \(u\) e \(dv\)

O método é eficaz apenas se a nova integral \( \int v\,du \) for mais simples que 
a original. Isso depende inteiramente de como \( u \) e \( dv \) são atribuídos, 
de modo que a escolha não é arbitrária. Uma estratégia prática é:

- Escolher \( u \) como o fator que se torna mais simples ao ser derivado.
- Escolher \( dv \) como o fator restante, de modo que \( v = \int dv \) seja fácil de calcular.


Uma ordem útil para selecionar \( u \) é a hierarquia conhecida pela sigla LIATE:

+ Funções logarítmicas
+ Funções trigonométricas inversas
+ Expressões algébricas
+ Funções trigonométricas
+ Funções exponenciais

A ordenação reflete como essas funções se comportam sob derivação. Funções logarítmicas e trigonométricas inversas simplificam consideravelmente ao serem derivadas, tornando-se candidatas naturais para \( u \). Funções exponenciais, por outro lado, permanecem essencialmente inalteradas após a derivação e geralmente são melhor atribuídas a \( dv \).

> Escolher \( u \) de acordo com essa hierarquia frequentemente reduz a complexidade da integral restante após uma única aplicação da fórmula

## Erros mais comuns

Alguns erros recorrentes merecem atenção ao aplicar a integração por partes.

Escolher \( dv \) de forma descuidada, em particular atribuir a \( dv \) um fator cuja integral \( v \) seja mais difícil de calcular que a integral original, frequentemente torna o problema pior em vez de melhor. Se a \( \int v\,du \) resultante for mais complexa que a inicial, vale a pena reconsiderar a atribuição antes de prosseguir.

Na versão da fórmula para integrais definidas, o termo de fronteira \( uv \big|_a^b \) deve ser calculado explicitamente. Omiti-lo é uma das fontes mais comuns de resultados incorretos, particularmente quando o cálculo se estende por várias linhas e a atenção se desvia para a integral que segue.

Erros de sinal durante a derivação são especialmente insidiosos em casos cíclicos, onde \( \sin(x) \) e \( \cos(x) \) se alternam e um sinal de menos mal posicionado se propaga por todo o cálculo. Acompanhar os sinais a cada passo, em vez de reconstruí-los no final, economiza bastante tempo.

Por fim, no caso indefinido, a constante de integração \( C \) deve aparecer no resultado final. Após aplicações repetidas da fórmula, é fácil perdê-la de vista, particularmente quando as integrais intermediárias são escritas sem ela. Um hábito confiável é carregar \( C \) explicitamente apenas no último passo e confirmar sua presença antes de escrever a resposta.

## Exemplo 1

Vamos considerar um exemplo resolvendo a seguinte integral:

\[
\int x^2 \ln(x) \, dx
\]

O integrando é um produto de uma função logarítmica e uma potência de \( x \). Seguindo a hierarquia LIATE, \( \ln(x) \) tem prioridade e é atribuída a \( f \), enquanto \( x^2 \) é atribuída a \( g' \):

\[
f(x) = \ln(x) \quad \rightarrow \quad f'(x) = \frac{1}{x}
\]

\[
g'(x) = x^2 \quad \rightarrow \quad g(x) = \frac{x^3}{3}
\]

Aplicando a fórmula, obtemos:

\[
\begin{align}
\int x^2 \ln(x)\, dx
&= \ln(x)\cdot\frac{x^3}{3} - \int \frac{1}{x}\cdot\frac{x^3}{3}\, dx + c \\[6pt]
&= \ln(x)\cdot\frac{x^3}{3} - \int \frac{x^2}{3}\, dx + c
\end{align}
\]

A integral restante é uma aplicação direta da regra da potência, consideravelmente mais simples que a original. Completando o cálculo, temos:

\[
\ln(x)\cdot\frac{x^3}{3} - \frac{x^3}{9} + c
\]

Colocando \( \frac{x^3}{3} \) em evidência, obtemos o resultado final na forma compacta:

\[
\frac{x^3}{3}\left(\ln(x) - \frac{1}{3}\right) + c
\]

## Exemplo 2

Algumas integrais não se resolvem após uma única aplicação da integração por partes. Em vez disso, a aplicação repetida leva de volta à integral original, uma situação que, em vez de sinalizar fracasso, abre caminho para uma resolução algébrica. O exemplo a seguir ilustra essa técnica. Resolva a seguinte integral:

\[
\int e^x\sin(x)\,dx
\]

Denote a integral por \( I \):

\[
I = \int e^x\sin(x)\,dx
\]

Seguindo a hierarquia LIATE, a função trigonométrica \( \sin(x) \) tem prioridade sobre a exponencial, então atribuímos \(u = \sin(x)\), \(dv = e^x\,dx\), do que resulta:

\[du = \cos(x)\,dx\]
\[ v = e^x\]

Aplicando a fórmula, obtemos:

\[
I = e^x\sin(x) - \int e^x\cos(x)\,dx
\]

A nova integral não é mais simples em estrutura que a original. Ela ainda envolve o produto de \( e^x \) e uma função trigonométrica. Aplicamos a integração por partes uma segunda vez, denotando:

\[
J = \int e^x\cos(x)\,dx
\]

e atribuindo, com a escolha anterior, \(u = \cos(x)\) e \(dv = e^x\,dx\). Obtemos:

\[du = -\sin(x)\,dx\]
\[v = e^x\]

Isso dá:

\[
J = e^x\cos(x) + \int e^x\sin(x)\,dx = e^x\cos(x) + I
\]

A integral original \( I \) reapareceu. Substituindo de volta na expressão 
para \( I \):

\[
I = e^x\sin(x) - \bigl(e^x\cos(x) + I\bigr)
\]

Ambas as ocorrências de \( I \) agora aparecem na mesma equação. Reunindo-as no 
lado esquerdo:

\[
2I = e^x\sin(x) - e^x\cos(x)
\]

Dividindo tudo por 2 e adicionando a constante de integração:

\[
I = \frac{e^x}{2}\bigl(\sin(x) - \cos(x)\bigr) + c
\]

> A observação fundamental é que a estrutura cíclica transforma uma recursão aparentemente infinita em uma equação linear em \( I \), que pode ser resolvida diretamente. Essa técnica se aplica sempre que a integração por partes repetida retorna a integral original com um coeficiente não nulo.


## Exemplo 3

O exemplo a seguir ilustra a versão da fórmula para integrais definidas. Calcule:

\[
\int_0^1 x\ln(x)\, dx
\]

O integrando é um produto de uma função logarítmica e uma potência de \( x \). Seguindo a hierarquia LIATE, \( \ln(x) \) tem prioridade e é atribuída a \( f \), enquanto \( x \) é atribuída a \( g' \):

\[
f(x) = \ln(x) \quad \rightarrow \quad f'(x) = \frac{1}{x}
\]

\[
g'(x) = x \quad \rightarrow \quad g(x) = \frac{x^2}{2}
\]

Aplicando a forma da fórmula para integrais definidas:

\[
\begin{align}
\int_0^1 x\ln(x)\, dx
&= \left[\frac{x^2}{2}\ln(x)\right]_0^1 - \int_0^1 \frac{x^2}{2} \cdot \frac{1}{x}\, dx \\[0.4em]
&= \left[\frac{x^2}{2}\ln(x)\right]_0^1 - \frac{1}{2}\int_0^1 x\, dx
\end{align}
\]

O termo de fronteira exige cuidado em \( x = 0 \). Como \( \ln(1) = 0 \) e \( x^2\ln(x) \to 0 \) quando \( x \to 0^+ \), ambos os extremos se anulam:

\[
\left[\frac{x^2}{2}\ln(x)\right]_0^1 = 0
\]

A integral restante é uma aplicação padrão da regra da potência:

\[
\frac{1}{2}\int_0^1 x\, dx = \frac{1}{2} \cdot \frac{1}{2} = \frac{1}{4}
\]

Portanto:

\[
\int_0^1 x\ln(x)\, dx = -\frac{1}{4}
\]

> O limite \( \lim_{x \to 0^+} x^2 \ln(x) = 0 \) decorre do fato de que o crescimento polinomial domina o decaimento logarítmico próximo de zero. Esse tipo de análise de fronteira é essencial sempre que o integrando não está definido em um dos extremos.

## Fluxograma
- `Integral a resolver`
  - **SE** o integrando é um produto de duas funções \( f(x) \cdot g'(x) \)
    - _escolha u e dv via LIATE_
      atribua \( u \) ao fator que aparece primeiro na hierarquia  
      logarítmica, trigonométrica inversa, algébrica, trigonométrica, exponencial  
      atribua \( dv \) ao fator restante  
    - _calcule \( f'(x) \) e \( g(x) \)_
      derive \( u \) e integre \( dv \)
    - _aplique a fórmula_
      \(\int f\,g'\,dx = f(x)g(x) - \int f'(x)g(x)\,dx + c\)
    - **SE** a nova integral \( \int f'g\,dx \) é mais complexa que a original
      - _troque u e dv e reaplique_
        o objetivo é sempre uma integral restante mais simples
    - `SENÃO SE` a integral original reaparece (caso cíclico)
      - _reúna \( I \) em ambos os lados_
        a aplicação repetida leva de volta à integral original com um coeficiente não nulo
      - _resolva a equação linear em \( I \)_
        divida tudo pelo coeficiente e adicione a constante de integração
    - `SENÃO`
      - _calcule \( \int f'g\,dx \) _
        aplique a fórmula padrão apropriada, ou repita a integração por partes se necessário
      - **SE** a integral é definida
        - _calcule o termo de fronteira \( \bigl[f(x)g(x)\bigr]_a^b \) _
          calcule \( f(b)g(b) - f(a)g(a) \) explicitamente  
          omitir esse termo é um erro comum
        - _o resultado é um número_
          nenhuma manipulação adicional é necessária
      - `SENÃO`
        - _escreva a primitiva_
          \( f(x)g(x) - \int f'(x)g(x)\,dx + c \)
        - _verifique que \( c \) está presente_
          após aplicações repetidas é fácil perder a constante de vista; adicione-a explicitamente no último passo
  - `SENÃO`
    - _simplifique o integrando primeiro_
      expanda, fatore, aplique identidades trigonométricas ou separe em frações parciais
    - _recomece_
