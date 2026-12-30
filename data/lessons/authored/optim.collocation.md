# Colocação direta

A colocação direta discretiza tanto o estado quanto o controle e impõe a dinâmica como restrições de igualdade nos pontos de colocação. O otimizador então trata estados e controles em conjunto sob um conjunto esparso de restrições.

## A transcrição

O horizonte é dividido em intervalos e, dentro de cada intervalo, o estado é aproximado por um polinômio. A dinâmica é imposta em nós escolhidos, que se tornam restrições de igualdade ligando intervalos consecutivos.

## Esparsidade

Cada restrição envolve apenas as variáveis de um ou dois intervalos. O jacobiano é, portanto, em faixas, e um solucionador linear esparso mantém o custo próximo de linear no número de intervalos.

## Precisão versus robustez

Mais nós melhoram a aproximação da dinâmica, mas ampliam o problema. A colocação tolera dinâmicas instáveis muito melhor do que o método de tiro, porque o estado é uma variável de decisão e não uma saída de simulação.

Para verificar seu entendimento, divida o horizonte, acople intervalos vizinhos e adicione nós para ganhar precisão.

A colocação troca um espaço de decisão maior por uma estrutura esparsa e um erro de dinâmica que não se acumula ao longo do horizonte.
