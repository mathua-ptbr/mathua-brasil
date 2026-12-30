# Dualidade forte

A dualidade forte diz que o melhor valor dual é igual ao ótimo primal, de modo que a folga se fecha. Para problemas convexos, ela vale sob uma qualificação de restrição, como a condição de Slater. Quando ela vale, uma solução dual certifica uma solução primal e os multiplicadores passam a ter significado como preços.

## Testando uma folga nula

Calcule o melhor valor primal e o melhor valor dual e, em seguida, compare-os. A igualdade certifica a dualidade forte para aquela instância. Uma folga pequena e não nula pode ser numérica ou pode indicar que a qualificação falha, e as duas situações não podem ser distinguidas apenas pelos números.

## Encontrando um par primal-dual

Um par é ótimo quando ambos são viáveis e a folga é nula. Na prática, um solver retorna ambos, e a verificação consiste em checar a viabilidade e a folga. Para um problema de programação linear, o par também satisfaz a folga complementar, o que fornece uma segunda verificação.

## Decidindo a aplicabilidade

A dualidade forte é garantida para problemas de programação linear e para problemas convexos que satisfazem uma qualificação. Ela pode falhar para problemas não convexos e também pode falhar para problemas convexos sem uma qualificação. Decidir a aplicabilidade significa verificar a classe do problema e, no caso convexo, verificar a qualificação em vez de assumi-la.

A dualidade forte converte um limitante em uma igualdade. É o que permite que uma solução dual substitua uma solução primal e o que torna os preços-sombra exatos em vez de aproximados.
