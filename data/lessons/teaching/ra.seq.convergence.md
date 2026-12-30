# Convergência de Sequências

**Convergência:** uma sequência converge para L quando, a partir de certa posição, todo termo fica a uma distância positiva prescrita qualquer de L; L é então o limite da sequência.

## A definição por épsilon

Uma sequência converge para L quando, para todo épsilon positivo, existe um inteiro positivo N tal que todo termo a partir da posição N fica a menos de épsilon de L. A ordem dos quantificadores importa: o épsilon é escolhido primeiro e por um adversário, e N pode depender de épsilon. A definição não diz com que rapidez os termos se aproximam de L, apenas que eles eventualmente permanecem próximos. Uma sequência que não converge é divergente, e a divergência inclui tanto a fuga para o infinito quanto a oscilação sem fim.

## Resolvido: uma razão de polinômios

Considere o termo formado por a n mais b sobre c n mais d, com c diferente de zero. Divida numerador e denominador por n, o que não altera a fração, mas revela sua cauda: os termos constantes contribuem com b sobre n e d sobre n, ambos os quais encolhem para zero, deixando a razão a sobre c. Assim, o limite é a razão dos coeficientes principais, quaisquer que sejam as constantes. As constantes b e d afetam quão cedo os termos ficam próximos, mas não onde eles se estabilizam.

## Unicidade e limitação

Uma sequência tem no máximo um limite, pois dois limites diferentes teriam cada um de manter a cauda próxima enquanto as duas vizinhanças são disjuntas. Toda sequência convergente é limitada, já que a cauda permanece perto do limite e apenas finitos termos anteriores restam. A recíproca é falsa: alternar entre menos um e um é limitado, mas não convergente, porque a cauda nunca se estabiliza. A limitação é necessária para a convergência, mas não suficiente, e o ingrediente que falta é que os termos devem parar de vagar.
