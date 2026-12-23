# Convolução de Variáveis Aleatórias

A **convolução** fornece a distribuição de uma soma de variáveis aleatórias independentes a partir das distribuições das parcelas.

## Somas de variáveis independentes

Se $X$ e $Y$ são independentes, então as médias se somam e as variâncias se somam:
$$E[X+Y] = E[X] + E[Y], \qquad \operatorname{Var}(X+Y) = \operatorname{Var}(X) + \operatorname{Var}(Y).$$
Famílias nomeadas frequentemente permanecem dentro da mesma família. Variáveis de Poisson independentes somam suas taxas. Variáveis normais independentes somam suas médias e suas variâncias. Uma soma de variáveis de Bernoulli independentes com a mesma probabilidade de sucesso é binomial.

## A fórmula da convolução

Para variáveis discretas, a massa de uma soma é uma soma sobre todas as divisões do valor alvo:
$$P(X+Y=k) = \sum_x P(X=x)P(Y=k-x).$$
Para variáveis contínuas, a mesma ideia se torna uma integral:
$$f_{X+Y}(z) = \int_{-\infty}^{\infty} f_X(x) f_Y(z-x)\,dx.$$
A fórmula usa a independência: a probabilidade conjunta do par se fatora no produto das duas probabilidades marginais.

## Exemplos discretos e contínuos

Sejam $X$ e $Y$ variáveis de Bernoulli independentes com probabilidade de sucesso $1/2$. A soma delas é 0 com probabilidade $1/4$, 1 com probabilidade $1/2$ e 2 com probabilidade $1/4$. O valor do meio tem duas divisões possíveis, então sua probabilidade é dobrada.

Para variáveis contínuas, sejam $X$ e $Y$ variáveis uniformes independentes no intervalo de 0 a 1. A soma delas tem densidade triangular: ela sobe de 0 até 1 e depois cai de volta até 0. No ponto médio, a densidade é 1. Em um ponto a um quarto do caminho a partir de um extremo, ela é $1/4$. Duas variáveis exponenciais independentes com taxa $\lambda$ somam-se em uma variável gama com forma 2 e taxa $\lambda$.
