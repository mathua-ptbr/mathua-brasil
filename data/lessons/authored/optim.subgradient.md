# Subgradientes

Um subgradiente generaliza a derivada para uma função convexa que tem um bico. Em um ponto diferenciável, o subgradiente é o gradiente, e em um bico é qualquer inclinação de uma reta que fica abaixo do gráfico. O conjunto de todas essas inclinações é o subdiferencial, e é o que um método não suave realmente utiliza.

## Testando um subgradiente

Um vetor é um subgradiente em um ponto quando a função linear que passa por esse ponto com essa inclinação nunca excede a função em nenhum lugar. Para o valor absoluto em zero, toda inclinação entre menos um e um passa no teste, então o subdiferencial é um intervalo. Testar uma inclinação candidata significa verificar a desigualdade global, não apenas as derivadas laterais à esquerda e à direita localmente.

## O subdiferencial de um valor absoluto

Para o valor absoluto, o subdiferencial é um único número longe de zero, igual ao sinal, e o intervalo de menos um a um em zero. Para um valor absoluto ponderado, o intervalo é escalado pelo peso. Para uma soma de valores absolutos, o subdiferencial é a soma dos intervalos, que é novamente um intervalo cujos extremos são as somas dos extremos.

## Retas de suporte

Um subgradiente define uma reta de suporte que toca o gráfico no ponto e fica abaixo dele em todos os lugares. A reta é o modelo de primeira ordem em que um método não suave confia, e um passo é dado ao longo de sua inclinação. Em um bico, a escolha da inclinação dentro do subdiferencial determina a direção, e é por isso que o método pode estagnar ou ziguezaguear quando a escolha é arbitrária.

Objetivos não suaves são comuns assim que aparecem valores absolutos, máximos ou perdas hinge. O subgradiente é o menor objeto que ainda sustenta um argumento de descida, e o subdiferencial descreve a ambiguidade em um bico.
