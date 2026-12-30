# Iteração inversa de potência

A iteração inversa de potência aplica o método das potências à inversa de uma matriz deslocada. Ela converge para o autovalor mais próximo do deslocamento.

## O deslocamento

O método calcula com \((A-\sigma I)^{-1}\). Seu autovalor dominante corresponde ao autovalor de \(A\) mais próximo de \(\sigma\).

Com deslocamento zero, ele encontra o autovalor de menor módulo. Um bom deslocamento pode mirar um autovalor escolhido.

Se o deslocamento for igual a um autovalor exatamente, a matriz deslocada é singular e a iteração precisa de um passo modificado.

## Convergência

A taxa de convergência depende de quanto o autovalor alvo está mais próximo do deslocamento do que o próximo mais próximo.

Se dois autovalores estiverem igualmente próximos do deslocamento, a convergência pode ser lenta. O deslocamento deve evitar esse empate.

Um deslocamento muito próximo do alvo torna o primeiro fator grande e a convergência rápida.

## A conexão com o método das potências

O método das potências sobre \(A\) converge para o autovalor de maior módulo. A iteração inversa de potência inverte a ordenação por meio da inversa.

Os dois métodos são a mesma iteração aplicada a matrizes diferentes. Ambos precisam de um vetor inicial com componente na direção do alvo.

Na prática, cada passo da iteração inversa de potência resolve um sistema linear em vez de formar uma inversa.
