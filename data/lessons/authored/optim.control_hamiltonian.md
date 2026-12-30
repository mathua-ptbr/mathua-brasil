# O hamiltoniano de controle

O hamiltoniano reúne o custo corrente e a dinâmica em uma única função escalar do estado, do controle e do costado. Minimizá-lo em relação ao controle a cada instante fornece o controle ótimo como uma decisão pontual.

## A definição

O hamiltoniano é o custo corrente mais o produto interno do costado com a derivada do estado. O costado desempenha o papel de um multiplicador associado à dinâmica em cada instante.

## Minimização pontual

Em um ótimo interior, a derivada do hamiltoniano em relação ao controle se anula. Com uma restrição sobre o controle, a minimização torna-se um problema com restrições a cada instante, e a solução pode estar na fronteira.

## A equação do costado

O costado obedece a uma equação diferencial determinada pela derivada do hamiltoniano em relação ao estado, integrada de trás para frente a partir da condição terminal. Estado e costado juntos formam um problema de valor de contorno de dois pontos.

Para verificar seu entendimento, some o custo corrente, derive em relação ao controle e integre de trás para frente.

O hamiltoniano converte um problema de cálculo variacional em uma minimização pontual mais um problema de valor de contorno, que é a forma que todo método indireto resolve.
