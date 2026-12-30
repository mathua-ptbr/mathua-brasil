# Regra de Simpson

**Regra de Simpson:** ajusta uma parábola pelos dois extremos e pelo ponto médio, integra-a exatamente e pondera os extremos uma vez e o ponto médio quatro vezes.

## Ajuste de uma parábola

Uma reta não consegue capturar a curvatura, então a regra de Simpson ajusta uma parábola por três valores e a integra exatamente. Os pesos resultantes são um para cada extremo e quatro para o ponto médio, tudo sobre seis, multiplicado pela largura. A regra é exata para qualquer polinômio de grau até três, embora a parábola tenha apenas grau dois, porque o termo de erro cúbico se cancela por simetria.

## Exemplo resolvido: a função quadrado em um intervalo

Para a função quadrado no intervalo de zero a um, os valores nos extremos são zero e um, e o valor no ponto médio é um quarto. A soma ponderada é zero mais quatro vezes um quarto mais um, que é dois, sobre seis, resultando em um terço. Essa é a integral exata, porque a função quadrado tem grau inferior a três.

## Por que é a regra padrão

A regra de Simpson é exata para cúbicas e tem um erro proporcional à quarta potência da largura vezes a quarta derivada. Isso é duas ordens melhor que a regra do trapézio para o mesmo número de amostras, a um custo adicional quase nulo. É a regra padrão sempre que o integrando é suave e os pontos de amostragem podem ser escolhidos.
