# A razão de rigidez

Um sistema rígido contém taxas que diferem em ordens de magnitude. A razão de rigidez mede essa dispersão e determina o quanto um passo é limitado pela estabilidade em vez da precisão.

## A definição

A razão é o maior autovalor em módulo dividido pelo menor. De forma equivalente, é a escala de tempo mais longa dividida pela mais curta, de modo que uma razão grande significa que a solução apresenta comportamento tanto lento quanto rápido.

## Por que os métodos explícitos sofrem

Um método explícito só é estável quando o passo multiplicado pelo maior autovalor está dentro de uma região limitada. O passo fica então atrelado ao modo rápido, mesmo depois que esse modo já decaiu e resta apenas o modo lento.

## O sintoma

Um solucionador explícito dá muito mais passos do que a precisão da resposta exige. O passo é escolhido pela estabilidade, e reduzir a tolerância não muda nada até que o limite de estabilidade seja atingido.

Para verificar sua compreensão, identifique os autovalores extremos, escreva o limite de estabilidade e observe a contagem de passos.

A rigidez é uma propriedade do espectro, e não da solução, e a razão é o número que prevê o trabalho desperdiçado.
