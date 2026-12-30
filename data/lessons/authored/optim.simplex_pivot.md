# O pivô do simplex

O método simplex passa de uma solução básica viável para uma adjacente trocando uma variável básica por uma variável não básica. A troca é um pivô, e as regras para escolher a variável que entra e a que sai garantem que o objetivo não aumenta. Repetir até que não exista troca que melhore dá um vértice ótimo.

## Escolhendo uma variável que entra

Na linha do objetivo, um custo reduzido negativo para uma variável não básica significa que aumentar essa variável diminui o objetivo. Qualquer coluna desse tipo pode entrar, e a mais negativa é uma escolha comum. Se todo custo reduzido for não negativo, a base atual é ótima e o método para.

## Realizando um pivô

Divida a linha do pivô pela entrada do pivô para torná-la um, depois elimine a coluna que entra de todas as outras linhas, incluindo a linha do objetivo. O resultado é um novo quadro com uma nova base. O lado direito permanece não negativo se a linha que sai foi escolhida pelo teste da razão mínima.

## Testando a otimalidade

A otimalidade é a ausência de uma coluna que entra e melhora. No quadro, isso significa que toda entrada da linha do objetivo é pelo menos zero para um problema de minimização. O teste é local ao quadro, mas certifica a otimalidade global por causa da dualidade da programação linear.

O pivô é o passo elementar do método simplex. Um pivô, um teste da razão e uma verificação de otimalidade bastam para acompanhar qualquer instância pequena à mão.
