# Sequências de Cauchy

**Sequência de Cauchy:** uma sequência cujos termos, a partir de certo ponto, tornam-se e permanecem arbitrariamente próximos uns dos outros, de modo que quaisquer dois termos além de certa posição estejam a uma distância menor que qualquer valor positivo prescrito.

## A definição

Uma sequência é de Cauchy quando, para todo épsilon positivo, existe uma posição N tal que quaisquer dois termos a partir de N estejam a uma distância menor que épsilon entre si. A definição compara os termos diretamente e nunca nomeia um limite, o que a torna útil quando o limite é desconhecido. Toda sequência convergente é de Cauchy, porque dois termos ambos próximos do limite estão próximos entre si pela desigualdade triangular. O interesse está na recíproca, que exige a completude.

## Cauchy e convergente

Nos números reais, uma sequência converge exatamente quando é de Cauchy, propriedade chamada de completude dos reais. Em um corpo ordenado geral, as duas noções podem diferir. Toda sequência de Cauchy é limitada, pois além do limiar todos os termos ficam em um intervalo fixo e apenas finitos deles vêm antes. Uma sequência de Cauchy com uma subsequência convergente converge, para o limite da subsequência, porque a propriedade de Cauchy puxa toda a cauda para esse limite.

## Resolvido: os racionais são incompletos

Tome os números racionais obtidos truncando a expansão decimal da raiz quadrada de dois após cada vez mais dígitos. Quaisquer dois desses truncamentos ficam, a partir de certo ponto, a uma distância menor que qualquer épsilon prescrito entre si, de modo que a sequência é de Cauchy nos racionais. Se ela convergisse para um limite racional, esse limite teria que ter quadrado igual a dois, e nenhum racional tem. Logo, a sequência é de Cauchy mas não tem limite entre os racionais, o que é exatamente a falha de completude que os reais corrigem.
