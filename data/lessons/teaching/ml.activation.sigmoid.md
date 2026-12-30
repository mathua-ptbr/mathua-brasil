# Ativação Sigmoid

**Sigmoid:** A sigmoid é $\sigma(x) = 1/(1+e^{-x})$. Ela leva toda a reta real ao intervalo $(0, 1)$, é crescente e vale 0,5 em zero. Em uma rede, ela transforma um escore linear em uma probabilidade.

## Um degrau suave de 0 a 1

Diferentemente do degrau do perceptron, a sigmoid é diferenciável em todos os pontos, de modo que um gradiente pode atravessá-la. Sua saída nunca é exatamente 0 ou 1, o que mantém finitos os logaritmos das previsões, e ela é simétrica em relação ao ponto $(0, 0,5)$: $\sigma(-x) = 1 - \sigma(x)$.

## Resolvido: sigma de entradas exatas

1. $\sigma(0) = 1/(1+e^0) = 1/2 = 0,5$.
2. $\sigma(\ln 3) = 1/(1+e^{-\ln 3}) = 1/(1 + 1/3) = 3/4 = 0,75$.
3. $\sigma(-\ln 3) = 1/(1 + 3) = 1/4 = 0,25$.

O par $\ln 3$ e $-\ln 3$ fornece probabilidades que somam 1, o que é a simetria acima em números.

## Por que a derivada é pequena

Derivando, obtém-se $\sigma'(x) = \sigma(x)(1 - \sigma(x))$, cujo máximo é $1/4$ em $x = 0$. Uma cadeia de camadas sigmoid, portanto, multiplica fatores não maiores que $1/4$, que é o mecanismo por trás do desaparecimento dos gradientes em redes profundas.
