# Métodos de conjunto ativo

Um método de conjunto ativo mantém um conjunto de trabalho de restrições tratadas como igualdades. Ele resolve o subproblema com restrições de igualdade, verifica os multiplicadores e atualiza o conjunto de trabalho adicionando ou removendo uma restrição. O nome descreve a estrutura de dados tanto quanto o algoritmo.

## Escolha do conjunto de trabalho

Comece de um ponto viável e de um conjunto de restrições ativas. Resolva o problema com restrições de igualdade nesse conjunto. Se um multiplicador for negativo, a restrição correspondente deve sair do conjunto de trabalho. Se o passo violar outra restrição, essa restrição entra no conjunto.

## Dando um passo de conjunto ativo

Resolva o sistema KKT para o conjunto de trabalho atual para obter uma direção e, em seguida, dê o maior passo que mantenha a viabilidade. Um passo bloqueado adiciona a restrição bloqueadora ao conjunto. Um passo completo com um multiplicador negativo remove a restrição problemática. Cada iteração altera o conjunto em uma restrição.

## Teste de otimalidade em uma face

Na face definida pelo conjunto de trabalho, a otimalidade significa que o gradiente reduzido se anula e todos os multiplicadores são não negativos. O teste é o teste KKT restrito à face. Um multiplicador negativo significa que uma direção para dentro da região viável reduz o objetivo, logo a face não é ótima.

Os métodos de conjunto ativo são finitos e exatos para problemas de programação quadrática. Eles tornam o conjunto de trabalho explícito, o que facilita a inspeção tanto do algoritmo quanto de seus modos de falha.
