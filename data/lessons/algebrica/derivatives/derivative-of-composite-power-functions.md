> Conteúdo adaptado de [Algebrica](https://algebrica.org/derivative-of-composite-power-functions/), CC BY-NC 4.0

## Funções potência compostas e derivadas

Já apresentamos anteriormente como calcular a [derivada](<../derivatives>) de uma função em um ponto usando a definição do [quociente diferencial](<../difference-quotient>). Também estudamos como derivar funções simples e [funções compostas](<the-derivative-of-a-composite-function/>). Agora, vejamos como derivar funções potência da forma:

\[D[f(x)]^{g(x)} \]

Para calcular a derivada de uma função desse tipo, utiliza-se uma combinação da regra [logarítmica](<../logarithms>) com a derivada de [funções exponenciais](<../exponential-function>). A fórmula geral para a derivada de \(f(x)^g(x)\), com \(f\) e \(g\) deriváveis, é a seguinte:

\[D[f(x)]^{g(x)} = f(x)^{g(x)} \left[ g'(x) \ln f(x) + g(x) \frac{f'(x)}{f(x)} \right ] \]

Onde:

  * \( f(x)^{g(x)} \) é a função original.
  * \( f'(x) \) é a derivada de \( f(x) \).
  * \( \ln f(x) \) é o logaritmo natural de \( f(x) \).
  * \( g'(x) \) é a derivada de \( g(x) \).


## Exemplo

Consideremos a função \( y = x^{2x} \) como exemplo e calculemos sua derivada.


Primeiro, vamos reescrever a função aplicando o logaritmo a ambos os lados:

\[\ln y = \ln(x^{2x})\]

Pelas propriedades dos logaritmos \(\log_a(b^c) = c \cdot \log_a(b)\)

A igualdade pode ser reescrita como:

\[\ln y = 2x \cdot \ln(x)\]


Como \(\ln y\) é uma função composta, sua derivada é

\[\frac{1}{y} \cdot y'\]

Vamos calcular a derivada do elemento do lado direito da igualdade \(2x \cdot \ln(x)\):

\[2 \cdot \ln(x) + 2x \cdot \frac{1}{x}\]

Obtemos:

\[\frac{1}{y} \cdot y' = 2 \cdot \ln(x) + 2x \cdot \frac{1}{x}\]


A igualdade pode ser reescrita como:

\[y' = y \cdot (2 \cdot \ln(x) + 2)\]

Como \(y = x^{2x}\), temos:

\[y' = x^{2x} \cdot (2 \cdot \ln(x) + 2)\]

Portanto, a derivada de \( y = x^2 \) é igual a:

\[x^{2x} \cdot (2 \cdot \ln(x) + 2)\]

## Teste você mesmo

  * \[\text{1. } \quad y = x^{2\cos(x)}\] [solução](<../derivative-a-1>)

  * \[\text{2. } \quad y = x^{\ln(x)}\] [solução](<../derivative-a-2>)


##### As funções propostas foram elaboradas para ajudá-lo a consolidar sua compreensão das derivadas de funções compostas. Tente resolvê-las de forma independente antes de verificar as soluções fornecidas.
