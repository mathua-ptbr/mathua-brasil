# Integração por Substituição


## Como a substituição simplifica a integração

A integração por substituição é uma técnica usada para simplificar uma integral introduzindo uma substituição adequada. Quando a integral não é direta de calcular, este método se mostra muito útil, pois permite reescrever a integral de uma função \(f(x)\) em termos de uma nova variável \(u\), simplificando o cálculo:

\[\int f(g(x))\\,g'(x)\\,dx = \int f(u)\\,du\]

O processo envolve os seguintes passos:

+ Introduza uma mudança de variável definindo \( u = g(x) \), em que \( g(x) \) é uma função escolhida adequadamente.
+ Calcule a transformação diferencial, dada por \( du = g'(x)dx. \)
+ Reescreva a integral em termos de \( u \), substituindo \( x \) e \( dx \) adequadamente, para obter uma expressão equivalente que costuma ser mais simples de resolver.
+ Depois de calcular a integral, volte à variável original \( x \) para expressar o resultado final em sua forma inicial.

> A ideia central é que a substituição reverte a regra da cadeia: reconhecer essa conexão facilita identificar quando e como aplicar a técnica.


O método de substituição é uma consequência direta da regra da cadeia para derivadas. Se \( F(x) = H(g(x)) \), então, pela regra da cadeia:

\[
F'(x) = H'(g(x))\\, g'(x)
\]

Portanto, sempre que o integrando tem a forma \(H'(g(x))\\, g'(x)\), ele é a derivada da função composta \( H(g(x)) \). A integração por substituição simplesmente reverte esse processo introduzindo \( u = g(x) \), reduzindo a integral a:

\[
\int H'(u)\\, du = H(u) + c
\]

## Reconhecendo quando usar a substituição

Antes de passar a exemplos concretos, é útil entender quando uma substituição provavelmente será eficaz. A técnica é mais natural quando o integrando contém uma função composta. Em muitos casos, a integral tem a forma geral:

\[
f(g(x))\\,g'(x)
\]

ou difere dela apenas por um fator constante. Quando esse padrão aparece, escolher \( u = g(x) \) simplifica a expressão, reduzindo a estrutura composta a uma única variável. Um sinal comum é a presença de expressões como \( (ax+b)^n \), \( \sqrt{ax+b} \), \( \ln(ax+b) \) ou \( e^{ax+b} \). Nesses casos, a função linear interna \( ax+b \) costuma ser uma candidata natural à substituição. De modo semelhante, em expressões racionais da forma:

\[
\frac{g'(x)}{g(x)}
\]

a derivada do denominador sugere a substituição \( u = g(x) \).

> Na prática, a ideia central é procurar uma expressão interna cuja derivada também apareça, exatamente ou a menos de uma constante multiplicativa, em outra parte do integrando. Quando essa relação está presente, a substituição normalmente transforma a integral em uma forma mais simples.

## Padrões de substituição

|                                        |                  |
| -------------------------------------- | ---------------- |
| \[ \int f(g(x))\\, g'(x)\\, dx \]    | \[ u = g(x) \] |
| \[ \int (ax+b)^n\\, dx \]            | \[ u = ax+b \] |
| \[ \int e^{ax+b}\]                   | \[ u = ax+b \] |
| \[\int \ln(ax+b)\\, dx \]            | \[ u = ax+b \] |
| \[ \int \dfrac{g'(x)}{g(x)}\\, dx \] | \[ u = g(x) \] |
## Exemplo 1

Considere a seguinte integral:

\[\int (2x+1)^3 \\,dx\]


Seja \( u = 2x + 1 \), o que simplifica a potenciação. Derivando ambos os lados em relação a \( x \), temos:

\[du = 2\\,dx\]

Resolvendo para \( dx \), obtemos:

\[dx = \frac{du}{2}\]


Expressando a integral inteiramente em termos de \( u \):

\[\int u^3 \cdot \frac{du}{2} = \frac{1}{2} \int u^3 \\,du\]

Agora calculamos a integral em \( u \), que foi reduzida a uma integral de potência da forma \( u^a \). Obtemos:

\[\frac{1}{2} \cdot \frac{u^4}{4} + c = \frac{1}{8} u^4 + c\]

Substituindo de volta \( u = 2x+1 \), obtemos:

\[\frac{1}{8} (2x+1)^4 + c\]

## Exemplo 2

Calcule a seguinte integral:

\[\int \frac{1}{3x-5} \\,dx\]


Seja \( u = 3x - 5 \), o que simplifica o denominador. Derivando ambos os lados em relação a \( x \), temos:

\[du = 3\\,dx\]

Resolvendo para \( dx \), obtemos:

\[dx = \frac{du}{3}\]


Expressando a integral inteiramente em termos de \( u \):

\[\int \frac{1}{u} \cdot \frac{du}{3} = \frac{1}{3} \int \frac{du}{u}\]

Agora calculamos a integral em \( u \), que foi reduzida a uma integral logarítmica da forma \( 1/u \). Obtemos:

\[\frac{1}{3} \ln |u| + c\]

Substituindo de volta \( u = 3x - 5 \), obtemos:

\[\frac{1}{3} \ln |3x - 5| + c\]

> A integração por substituição é uma técnica eficaz, mas escolher a substituição correta exige prática e a capacidade de reconhecer a estrutura do integrando.

## Exemplo 3

Calcule a seguinte integral:

\[\int x \sin(x^2)\\,dx\]


A substituição é menos imediata aqui, pois o integrando não corresponde ao padrão usual tão diretamente quanto nos exemplos anteriores. Seja \( u = x^2 \), o que simplifica o argumento da função seno. Derivando ambos os lados em relação a \( x \), obtemos:

\[du = 2x\\,dx\]

Resolvendo para \( dx \), obtemos:

\[dx = \frac{du}{2x}\]


Reescrevendo tudo em termos de \( u \), e como \( du = 2x\\,dx \), temos:

\[\int x \sin(u) \cdot \frac{du}{2x} = \frac{1}{2} \int \sin(u)\\,du\]


Agora calculamos a integral em \( u \):

\[\int \sin u\\,du = -\cos u\]

Assim:

\[\frac{1}{2} (-\cos u) + c = -\frac{1}{2} \cos u + c\]

Substituindo de volta \( u = x^2 \), obtemos:

\[-\frac{1}{2} \cos(x^2) + c\]

## Exemplo 4

Calcule a seguinte integral:

\[\int \cos x \sqrt{\sin x}\\,dx\]


Seja \( u = \sin x \), o que simplifica o termo com a raiz quadrada. Derivando ambos os lados em relação a \( x \), obtemos:

\[du = \cos x\\,dx\]

Como \( du = \cos x\\,dx \), podemos substituir diretamente na integral.


Substituindo \( u = \sin x \) e \( du = \cos x\\,dx \) na integral, obtemos:

\[\int \sqrt{u}\\,du = \int u^{1/2}\\,du\]


Agora calculamos a integral:

\[\int u^{1/2}\\,du = \frac{u^{3/2}}{\frac{3}{2}} = \frac{2}{3}u^{3/2} + c\]

Substituindo de volta \( u = \sin x \), obtemos:

\[\frac{2}{3} (\sin x)^{3/2} + c\]

## Substituições trigonométricas

A substituição trigonométrica se aplica quando uma integral envolve expressões polinomiais, racionais ou algébricas que podem ser simplificadas usando a identidade trigonométrica fundamental:

\[\sin^2 x + \cos^2 x = 1\]

que pode ser expressa nas seguintes formas:

\[
\begin{align*}
\cos^2 x &= 1 - \sin^2 x \\\\[0.5em]
\sec^2 x &= 1 + \tan^2 x \\\\[0.5em]
\tan^2 x &= \sec^2 x - 1
\end{align*}
\]

Para simplificar uma integral, escolha uma substituição adequada com base na expressão presente no integrando:

- Se o integrando contém \( 1 - x^2 \), use \( x = \sin u \).
- Se o integrando contém \( 1 + x^2 \), use \( x = \tan u \).
- Se o integrando contém \( x^2 - 1 \), use \( x = \sec u \).

> Uma discussão completa da substituição trigonométrica, incluindo a justificativa geométrica e exemplos totalmente resolvidos, é apresentada na seção dedicada Substituição Trigonométrica para Integrais.

## Exemplo 5

Calcule a seguinte integral:

\[\int \frac{1}{\sqrt{9-x^2}}\\,dx\]


Para expressões da forma \( a^2 - x^2 \), uma substituição natural é:

\[x = 3\sin u\]

Derivando ambos os lados:

\[dx = 3\cos u\\,du\]


Substituindo \( x = 3\sin u \) no denominador:

\[\sqrt{9-x^2} = \sqrt{9-9\sin^2 u} = \sqrt{9(1-\sin^2 u)}\]

Como \( \sin^2 u + \cos^2 u = 1 \), obtemos:

\[\sqrt{9(1-\sin^2 u)} = \sqrt{9\cos^2 u} = 3\cos u\]

Assim, a integral se transforma em:

\[\int \frac{3\cos u\\,du}{3\cos u} = \int du = u+c\]

> Este passo pressupõe \( \cos u \geq 0 \), o que vale, pois a substituição \( x = 3\sin u \) implica \( u \in [-\pi/2,\\,\pi/2] \).


A partir da substituição \( x = 3\sin u \), resolvendo para \( u \) pela função arco-seno, obtemos:

\[u = \arcsin\left(\frac{x}{3}\right)\]

Assim:

\[\arcsin\left(\frac{x}{3}\right) + c\]

## Regra de substituição para integrais definidas

Ao aplicar a substituição para calcular integrais definidas, os limites de integração devem ser ajustados para refletir a nova variável. Se os limites não forem alterados, o resultado será incorreto. Dada a substituição \( u = g(x) \), temos:

\[\int_{a}^{b} f(g(x))\\,g'(x)\\,dx = \int_{g(a)}^{g(b)} f(u)\\,du\]

## Exemplo 6

Calcule a seguinte integral definida:

\[\int_{0}^{1} x\cos(x^2)\\,dx\]


Usando a substituição \( u = x^2 \), obtemos:

\[du = 2x\\,dx \qquad dx = \frac{du}{2x}\]


Os limites de integração devem ser atualizados. Quando \( x = 0 \), então \( u = 0 \); quando \( x = 1 \), então \( u = 1 \). Neste caso, os limites transformados coincidem com os originais, embora isso não ocorra em geral. Obtemos:

\[\int_{0}^{1} x\cos(x^2)\\,dx = \int_{0}^{1} \cos u \cdot \frac{du}{2} = \frac{1}{2}\int_{0}^{1} \cos u\\,du\]

Calculando a integral, obtemos:

\[\frac{1}{2}\sin u\Big|_{0}^{1} = \frac{1}{2}(\sin 1 - \sin 0) = \frac{\sin 1}{2}\]

## Fluxograma

- `Integral a resolver`
  - **SE** o integrando corresponde a uma forma conhecida
    - _integre diretamente_ aplique a fórmula padrão correspondente (potência, exponencial, trigonométrica…)
  - `SENÃO SE` o integrando contém \( a^2 - x^2 \) ou \( a^2 + x^2 \) ou \( x^2 - a^2 \)
    - _escolha a substituição trigonométrica_
       \[\begin{align*}
      a^2 - x^2 &\rightarrow x = a\sin u \\\\[3pt]
      a^2 + x^2 &\rightarrow x = a\tan u \\\\[3pt]
      x^2 - a^2 &\rightarrow x = a\sec u
      \end{align*}\]
    - _calcule \( dx \) a partir da substituição_
      derive ambos os lados: por exemplo, \( x = a\sin u \rightarrow dx = a\cos u\\,du \)
    - _aplique a identidade pitagórica_
      o radical se reduz a uma única função trigonométrica
    - _integre em \( u \) _
      o resultado agora é uma integral trigonométrica padrão
    - **SE** a integral é definida
      - _atualize os limites de integração_
        substitua \( a \) e \( b \) pelos valores correspondentes de \( u \) antes de calcular
      - _calcule e pare_
        o resultado é um número, não é necessário voltar à variável original
    - `SENÃO`
      - _volte à variável original usando a função inversa_
        expresse o resultado em termos da variável original \( x \)
  - `SENÃO SE` o integrando tem a forma \( f(g(x)) \cdot g'(x) \)
    - _faça \( u = g(x) \) _
      escolha a função interna cuja derivada aparece no integrando
    - _calcule \( du = g'(x)\\,dx \) _
      se necessário, resolva para \( dx \) e ajuste qualquer fator constante
    - _reescreva a integral inteiramente em \( u \) _
      toda ocorrência de \( x \) e \( dx \) deve ser substituída
    - _integre em \( u \) _
      aplique a fórmula padrão adequada
    - **SE** a integral é definida
      - _atualize os limites de integração_
         substitua \( a \) e \( b \) por \( g(a) \) e \( g(b) \) antes de calcular
      - _calcule e pare_
        o resultado é um número, não é necessário voltar à variável original
    - `SENÃO`
      - _substitua de volta \( u = g(x) \) _
        expresse a primitiva em termos da variável original \( x \)
  - `SENÃO`
    - _simplifique o integrando primeiro_
      expanda, fatore, use identidades trigonométricas ou decomponha em frações parciais
    - _recomece_
