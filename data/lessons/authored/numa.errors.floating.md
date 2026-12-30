# Erro de representação em ponto flutuante

Um computador armazena números em uma quantidade fixa de dígitos binários. A maioria das frações decimais não pode ser representada exatamente nesse formato, então todo valor armazenado pode já carregar um pequeno erro antes mesmo de qualquer aritmética começar. Compreender esse erro é o primeiro passo para confiar em um resultado numérico.

## Números que uma máquina consegue armazenar

Números em ponto flutuante são escritos como um sinal, um significando e um expoente. O significando tem uma quantidade fixa de bits, então existem apenas finitamente muitos valores em qualquer intervalo. A distância entre valores vizinhos é o épsilon de máquina naquela escala.

Um número como 0,1 não tem expansão binária finita, assim como \(1/3\) não tem expansão decimal finita. O valor armazenado é o número representável mais próximo, e a diferença é o erro de representação. Ele é pequeno, mas não é zero.

## Erro absoluto e relativo

O erro absoluto é o tamanho da diferença: \(|\hat x-x|\). O erro relativo divide pelo valor verdadeiro: \(|\hat x-x|/|x|\). O erro relativo costuma ser a medida mais informativa porque leva em conta a escala.

Um erro absoluto de 0,01 é grave para um comprimento de 0,05 e desprezível para um comprimento de 1000. O erro relativo diz em qual caso você está. O erro percentual é o erro relativo multiplicado por cem.

## Algarismos significativos

O número de algarismos significativos corretos é aproximadamente o logaritmo negativo do erro relativo. Um erro relativo de \(10^{-3}\) deixa cerca de três algarismos corretos. Arredondar para uma quantidade declarada de algarismos significativos mantém os algarismos iniciais e substitui o restante por zeros.

Os algarismos significativos contam a partir do primeiro dígito diferente de zero, não a partir da vírgula decimal. Zeros à direita depois da vírgula decimal são significativos; zeros à esquerda não são. Relatar mais algarismos do que o erro justifica sugere uma precisão que o cálculo não possui.
