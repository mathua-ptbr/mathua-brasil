# Derivadas de Funções Hiperbólicas

**Funções hiperbólicas:** $\sinh x = (e^x - e^{-x})/2$ e $\cosh x = (e^x + e^{-x})/2$, com $\tanh x = \sinh x/\cosh x$. Suas derivadas decorrem das exponenciais e formam pares sem as trocas de sinal das funções circulares.

## Definidas a partir de exponenciais

Derivar as definições fornece $(\sinh x)' = \cosh x$ e $(\cosh x)' = \sinh x$. O sinal de menos em $\sinh$ e o sinal de mais em $\cosh$ cancelam o sinal produzido ao derivar $e^{-x}$, e é por isso que o par se fecha sobre si mesmo. A identidade $\cosh^2 x - \sinh^2 x = 1$ desempenha o papel que $\sin^2 + \cos^2 = 1$ desempenha para as funções circulares.

## Resolvido: as três derivadas básicas

1. $(\sinh x)' = \cosh x$.
2. $(\cosh x)' = \sinh x$.
3. $(\tanh x)' = 1/\cosh^2 x$, pois a regra do quociente e a identidade acima deixam $\cosh^2 - \sinh^2$ sobre $\cosh^2$.

## Regra da cadeia com funções hiperbólicas

A regra da cadeia se aplica exatamente como se aplica às funções circulares. Para $f(x) = \sinh(3x)$, a derivada é $3\cosh(3x)$; para $f(x) = \cosh(x^2)$, é $2x\sinh(x^2)$. Para $\tanh(x/2)$, a derivada externa é $1/\cosh^2(x/2)$ e a derivada interna é $1/2$, então o resultado é $(1/2)/\cosh^2(x/2)$.
