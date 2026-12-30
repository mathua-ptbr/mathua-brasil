# Decaimento de peso como restrição

O decaimento de peso pode ser lido como uma penalidade ou como uma projeção. As duas leituras coincidem no caso mais simples e divergem quando o passo é adaptativo.

## A visão de penalidade

Adicionar uma norma ao quadrado ao objetivo produz um termo de gradiente proporcional aos parâmetros. A intensidade da contração depende então de como o otimizador escala esse termo.

## A visão de projeção

Encolher os parâmetros por um fator fixo a cada passo é uma projeção suave em direção à origem. É independente do gradiente e, portanto, do denominador adaptativo.

## Escolhendo a intensidade

A taxa de decaimento define a escala de tempo na qual um parâmetro sem sinal de gradiente retorna a zero. Ela deve ser lenta em comparação com o aprendizado e rápida em comparação com a duração da execução.

Para verificar seu entendimento, adicione uma norma ao quadrado, encolha por um fator e defina uma escala de tempo.

Separar as duas visões deixa claro por que o decaimento desacoplado é preferido com métodos adaptativos e por que o mesmo coeficiente se comporta de maneira diferente sob descida do gradiente simples.
