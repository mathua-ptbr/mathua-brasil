# Preços-sombra

Um preço-sombra é a taxa à qual o objetivo ótimo varia quando o lado direito de uma restrição aumenta em uma unidade. Ele é igual à variável dual correspondente na otimalidade e só é válido enquanto a base ótima permanecer a mesma. Os preços-sombra são a leitura econômica de uma solução dual.

## Interpretando um preço-sombra

Tome o multiplicador da restrição na solução dual ótima. Seu sinal segue a convenção da forma primal, e seu módulo é a variação por unidade do lado direito. Um preço nulo significa que a restrição não é ativa no ótimo atual.

## Estimando uma variação de restrição

Para uma pequena variação dentro do intervalo admissível, o novo objetivo é aproximadamente o objetivo antigo mais o preço vezes a variação. A estimativa é exata para programas lineares dentro do intervalo e aproximada para problemas não lineares. Fora do intervalo, a base muda e o preço deixa de se aplicar.

## Comparando dois preços

Duas restrições podem ser ordenadas por seus preços, e o preço maior identifica a relaxação que rende mais objetivo por unidade. Uma comparação de preços só faz sentido dentro do mesmo intervalo e das mesmas unidades. Converter as unidades antes de comparar evita um erro de modelagem comum.

Os preços-sombra transformam um modelo resolvido em orientação. Eles indicam qual restrição relaxar primeiro e quanto vale uma relaxação, desde que o intervalo seja respeitado.
