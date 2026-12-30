# Método de penalidade quadrática

Um método de penalidade adiciona o quadrado da violação da restrição ao objetivo com um peso grande e resolve o problema irrestrito resultante. À medida que o peso cresce, os minimizadores se aproximam da viabilidade. O método é simples e robusto, e troca a viabilidade exata por uma sequência de problemas mais fáceis.

## Calculando um objetivo penalizado

Calcule o objetivo original e adicione o peso multiplicado pelo quadrado de cada violação de restrição. Um ponto viável não tem acréscimo. O valor penalizado é sempre pelo menos o valor original, e a diferença mede o quanto o ponto está sendo penalizado pela inviabilidade.

## Dando um passo de penalidade

Para um peso fixo, minimize o objetivo penalizado por qualquer método irrestrito. O minimizador é a próxima iteração. Aumentar o peso e repetir reduz a violação, ao custo de um condicionamento pior, pois a curvatura cresce com o peso.

## Escolhendo um parâmetro de penalidade

Um peso inicial pequeno mantém o problema bem condicionado, e um cronograma que o multiplica por uma constante equilibra os dois efeitos. A regra de parada compara a violação com uma tolerância. Um único peso enorme é numericamente ruim, ainda que pareça impor a restrição.

A penalidade quadrática é a ponte mais simples da otimização com restrições para a sem restrições. Sua fraqueza, precisão finita com peso finito e condicionamento crescente, motiva o lagrangiano aumentado.
