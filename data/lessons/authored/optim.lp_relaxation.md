# Relaxação de PL

A relaxação de PL abandona a restrição de integralidade e resolve o programa linear restante. Seu valor ótimo limita o ótimo inteiro, fornecendo uma cota inferior para um problema de minimização e uma cota superior para um de maximização. A diferença entre as duas medidas indica quanto custa a restrição de integralidade.

## Resolvendo uma relaxação

Remova os domínios inteiros, mantenha as restrições lineares e resolva o programa linear resultante. Se a solução ótima for inteira, ela também é ótima para o problema inteiro. Caso contrário, ela fornece uma cota e um ponto de partida para o ramificação.

## Comparando cotas

Para uma minimização, o valor da relaxação é no máximo o valor inteiro. A diferença é a lacuna de integralidade para aquela instância. Comparar a relaxação de duas formulações do mesmo problema mostra qual delas é mais justa, e a mais justa poda mais em uma busca de branch-and-bound.

## Testando uma lacuna de integralidade

Calcule o valor da relaxação e um valor inteiro viável. A lacuna é a diferença entre eles, e uma lacuna nula certifica que a solução inteira é ótima. Uma lacuna positiva diz apenas que a solução inteira pode ser melhorada, não que ela é.

A relaxação é a principal fonte de cotas em otimização discreta. Todo nó de branch-and-bound, todo argumento de arredondamento e toda afirmação sobre lacuna de integralidade parte dela.
