# Aumento de Dados

**Aumento de dados:** Expanda os dados de treino com transformações que preservam os rótulos, espelhamentos, recortes, rotações, variação de cor, cutout, mixup. As cópias aumentadas ensinam invariâncias que a arquitetura não possui, atuando como regularização por meio do tamanho efetivo dos dados.

## Resolvido: dobrando o CIFAR-10

Tome 50000 imagens de treino com recortes aleatórios mais espelhamentos horizontais:
1. A cada época, cada imagem aparece recortada de forma diferente, o modelo raramente vê os mesmos pixels duas vezes.
2. Os espelhamentos dobram as poses efetivas: cerca de 100000 visões distintas por época a partir de 50000 imagens armazenadas.
3. A generalização tipicamente ganha cerca de 2 pontos: o modelo aprende a invariância ao espelhamento em vez de memorizar orientações.

Assim, o aumento multiplica os dados sem coletar nenhum: a variedade vem das transformações, e os rótulos acompanham inalterados.

## Resolvido: um par de mixup

Tome duas amostras $x_1, x_2$ com rótulos one-hot $y_1, y_2$ e peso de mistura $\lambda = 0.3$:
1. Misture as entradas: $\tilde{x} = 0.3\,x_1 + 0.7\,x_2$.
2. Misture os rótulos de forma idêntica: $\tilde{y} = 0.3\,y_1 + 0.7\,y_2$.
3. Treine em $(\tilde{x}, \tilde{y})$: o modelo aprende um comportamento linear entre as amostras em vez de descontinuidades abruptas em cada ponto.

Assim, o mixup preenche as lacunas entre os pontos de dados com alvos suaves, fronteiras mais suaves, menos memorização.

## Quando o aumento quebra os rótulos

As transformações devem preservar o significado: espelhamentos horizontais mantêm gatos como gatos, mas girar o dígito 6 meia volta o transforma em 9, e o rótulo mente. Aumente apenas com transformações em relação às quais a tarefa é invariante; verifique se cada transformação mantém os rótulos verdadeiros.
