# Faixas de sensibilidade

Uma faixa de sensibilidade é o intervalo ao longo do qual uma alteração nos dados deixa a base ótima inalterada. Dentro da faixa, os preços-sombra permanecem válidos e a função objetivo varia linearmente. Fora dela, uma base diferente se torna ótima e o modelo precisa ser resolvido novamente.

## Encontrando uma faixa admissível

Varie um coeficiente mantendo a base fixa e exija que toda variável básica permaneça não negativa. As desigualdades do lado direito fornecem a faixa. O mesmo cálculo se aplica a um coeficiente da função objetivo, em que os custos reduzidos devem permanecer não negativos. A faixa é, portanto, deduzida, e não adivinhada.

## Testando uma alteração de coeficiente

Substitua o novo coeficiente e recalcule os valores afetados. Se a base permanecer inalterada, os preços-sombra não mudam e o novo valor da função objetivo decorre da fórmula linear. Se alguma variável básica se tornar negativa, a alteração está fora da faixa e o teste é encerrado.

## Atualizando a função objetivo

Dentro da faixa, a função objetivo varia pelo preço multiplicado pela alteração. Para um coeficiente da função objetivo, a variação é o valor da variável correspondente multiplicado pela alteração do coeficiente. Ambas as fórmulas são exatas para um problema de programação linear e não exigem nova resolução.

As faixas de sensibilidade indicam até onde uma conclusão pode ser levada. Elas são a diferença entre um número que é válido e um número que é válido nas proximidades.
