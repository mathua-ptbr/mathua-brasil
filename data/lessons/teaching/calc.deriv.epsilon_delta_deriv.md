# A derivada como limite

**Derivada por épsilon-delta:** a afirmação precisa de que um quociente de diferenças tende à derivada, o que controla o quociente de diferenças em vez dos valores da função.

## A afirmação precisa

A derivada de uma função em um ponto é definida como o limite do quociente de diferenças, e escrever esse limite na forma épsilon-delta controla o quociente. Para toda tolerância positiva deve existir uma distância positiva tal que qualquer entrada dentro dessa distância do ponto, mas diferente dele, torne o quociente de diferenças dentro da tolerância da derivada. A exclusão do próprio ponto é essencial, porque o quociente não está definido ali. Essa é a mesma estrutura de quantificadores do limite de uma função, aplicada ao quociente em vez de à função.

## O que a diferenciabilidade fornece

A diferenciabilidade em um ponto implica continuidade nesse ponto. O quociente de diferenças permanece próximo de um número finito, então a variação da função é esse número vezes a variação da entrada mais um pequeno erro, e à medida que a entrada se aproxima do ponto toda a variação tende a zero. A recíproca é falsa, e o valor absoluto em zero é o contraexemplo padrão. A derivada também pode deixar de ser contínua mesmo onde existe, de modo que a continuidade da função é uma propriedade estritamente mais fraca do que a diferenciabilidade.

## Limites laterais e bilaterais

A derivada é definida por um limite bilateral, então um bico, onde as inclinações laterais discordam, não tem derivada, ainda que ambas as derivadas laterais existam. Uma tangente vertical tem inclinações laterais infinitas e também não é diferenciável. A definição épsilon-delta torna essas falhas precisas: em um bico, nenhum número único pode estar dentro da tolerância do quociente por ambos os lados ao mesmo tempo. Reconhecer a exigência bilateral é o que separa uma derivada das taxas laterais que aparecem em problemas por partes.
