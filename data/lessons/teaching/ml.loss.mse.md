# Perda de Erro Quadrático Médio

**Erro quadrático médio:** Para previsões $y$ e alvos $t$ em $n$ amostras, $\text{MSE} = (1/n)\sum (y_i - t_i)^2$: a distância quadrática média. É não negativo, zero apenas na previsão perfeita, e pune erros grandes mais do que erros pequenos.

## Resolvido: MSE de duas previsões

Tome as previsões $[0, 1]$ contra os alvos $[1, 1]$:
1. Eleve cada erro ao quadrado: $(0-1)^2 = 1$ e $(1-1)^2 = 0$.
2. Some-os: $1 + 0 = 1$.
3. Divida por $n=2$: MSE $= 0,5$.

Assim, dobrar um erro de 1 para 2 quadruplicaria sua contribuição de 1 para 4; erros grandes dominam a perda.

## Resolvido: um passo de gradiente

Minimize $(1/2)(y-t)^2$ com previsão $y=2$, alvo $t=3$, taxa de aprendizado 0,1:
1. Derive: $d/dy\, (1/2)(y-t)^2 = y - t$, então o gradiente é $2 - 3 = -1$.
2. Dê o passo contra o gradiente: $y \leftarrow 2 - 0,1\cdot(-1) = 2,1$.
3. Verifique novamente a perda: $(2,1-3)^2 = 0,81$, abaixo de 1; o gradiente negativo apontou para o alvo.

Assim, o gradiente $y - t$ sempre aponta do alvo de volta para a previsão, e descer por ele puxa as previsões em direção aos alvos.

## Quando o MSE é a perda errada

O MSE mede a distância euclidiana para alvos contínuos, então na classificação ele fica estável quando o modelo erra com confiança: previsão 0,1 para o rótulo 1 dá MSE 0,81, pouco pior do que prever 0,5. A entropia cruzada, por outro lado, cresce sem limite nesse caso, e é por isso que a classificação a utiliza.
