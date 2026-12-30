# Subsequências

**Subsequência:** uma sequência obtida mantendo infinitos termos de uma sequência dada em sua ordem original, de modo que os índices aumentem estritamente.

## Definição e herança

Uma subsequência seleciona termos de uma sequência em posições estritamente crescentes. Como as posições aumentam, uma subsequência mantém a ordem da original e simplesmente descarta termos. Se a sequência original converge para L, toda subsequência também converge para L: o limiar que funcionou para a original também funciona para a subsequência, já que suas posições são todas pelo menos tão grandes. Descartar termos não pode mudar para onde os termos restantes se estabilizam, apenas a rapidez com que chegam.

## Convergência por meio de subsequências

Uma sequência converge para L exatamente quando toda subsequência converge para L. Uma direção é a herança. Para a outra, suponha que toda subsequência convergisse para L, mas a original não; então algum épsilon deixaria infinitos termos fora da vizinhança épsilon de L, e esses termos formariam uma subsequência que se mantém afastada de L, uma contradição. Essa equivalência é útil porque uma subsequência conveniente pode provar a convergência, enquanto duas subsequências com limites diferentes provam a divergência.

## Limites e pontos de acumulação

Os limites das subsequências convergentes de uma sequência são seus pontos limites, também chamados de pontos de acumulação. Uma sequência convergente tem exatamente um ponto limite, o seu limite. Uma sequência limitada que não é convergente tem pelo menos dois, que é como a sequência alternada de menos um e um tem ambos como pontos limites. O conjunto dos pontos limites mede o quanto uma sequência limitada oscila, e o maior e o menor deles são o limite superior e o limite inferior.
