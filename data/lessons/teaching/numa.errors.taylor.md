# Erro de truncamento de Taylor

**Erro de truncamento:** o erro que um método comete ao substituir um processo limite exato por uma aproximação finita, e ele se comporta como o próximo termo deixado de fora de uma expansão de Taylor.

## Interrompendo uma série

Métodos numéricos aproximam um limite, uma derivada ou uma integral por um número finito de operações, e a expansão de Taylor mostra o tamanho do termo deixado para trás. Um método é de ordem n quando seu erro local se comporta como o passo elevado à potência n mais um. O erro de truncamento é distinto do erro de arredondamento, que vem da precisão finita e não da matemática.

## Resolvido: reduzindo o passo à metade

Um método de segunda ordem tem erro global proporcional ao quadrado do passo, de modo que reduzir o passo à metade reduz o erro por um fator de quatro. Dobrar a precisão, portanto, exige um quarto do erro, e não a metade, e a razão entre erros sucessivos é um diagnóstico rápido da ordem. Métodos de quarta ordem melhoram por um fator de dezesseis a cada redução do passo à metade.

## Truncamento versus arredondamento

Diminuir o passo reduz o erro de truncamento, mas aumenta o número de operações e, portanto, o erro de arredondamento acumulado. O erro total, então, tem um mínimo em algum passo intermediário, além do qual o arredondamento domina. Escolher um passo é um compromisso entre os dois, e nenhum deles pode ser levado a zero isoladamente.
