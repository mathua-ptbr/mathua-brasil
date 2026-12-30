# Agregação de gradientes

A agregação combina vários gradientes de amostras antes de um passo. Um lote maior reduz a variância, e a forma como o lote é formado decide se a economia vem da média ou da correlação.

## Média do lote

A variância de uma média de amostras independentes cai com o tamanho do lote. Dobrar o lote reduz a variância pela metade, então o desvio padrão cai pela raiz quadrada de dois.

## Amostras correlacionadas

Quando as amostras são correlacionadas, a variância cai mais lentamente do que o tamanho do lote sugere. O tamanho efetivo da amostra é o tamanho do lote dividido por um mais a correlação média, que é o número que importa para o passo.

## Contabilização de custos

A agregação gasta o mesmo orçamento de amostras que vários passos individuais, mas produz uma única direção. Vale a pena quando o passo é caro, por exemplo quando a atualização toca uma matriz grande.

Para verificar seu entendimento, faça a média de amostras independentes, leve em conta a correlação e gaste um orçamento.

A agregação é a redução de variância mais simples e a linha de base em relação à qual os métodos de snapshot e de variáveis de controle são medidos.
