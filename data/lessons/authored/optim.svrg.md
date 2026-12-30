# Gradientes estocásticos com variância reduzida

Gradientes completos são precisos e caros. Um gradiente amostral é barato e ruidoso. O SVRG mantém um instantâneo dos parâmetros e um gradiente instantâneo e, em seguida, corrige cada gradiente amostral em relação ao instantâneo.

## A correção pelo instantâneo

Em um ponto de instantâneo, o método calcula um gradiente completo. Um gradiente amostral posterior é corrigido subtraindo-se o gradiente instantâneo da mesma amostra e somando-se o gradiente completo do instantâneo. A correção deixa o valor esperado inalterado e remove a maior parte do ruído próximo ao instantâneo.

## O laço interno

Cada passo interno sorteia uma amostra, forma o gradiente corrigido e dá um passo de gradiente. O instantâneo é atualizado após um número fixo de passos internos, geralmente uma vez por passagem sobre os dados. O custo de atualização é de um gradiente completo por passagem.

## O argumento da variância

O gradiente corrigido é não viesado porque os dois termos do instantâneo se cancelam em esperança. Sua variância diminui à medida que a iterada se aproxima do instantâneo, de modo que o método se comporta como um método de gradiente completo perto da solução, pagando um custo amostral por passo.

Para verificar seu entendimento, subtraia o gradiente instantâneo da amostra, sorteie uma amostra e cancele em esperança.

Um método com variância reduzida troca um piso de ruído mais baixo por memória para dois vetores e uma passagem completa periódica, o que é uma boa troca quando o número de amostras é grande.
