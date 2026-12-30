# Otimização por subgradiente da lagrangiana

O dual lagrangiano é côncavo e geralmente não suave, então seus multiplicadores são atualizados por passos de subgradiente. Cada passo usa o resíduo da restrição na solução relaxada como subgradiente.

## A função dual

O valor dual é o mínimo da lagrangiana sobre as variáveis inteiras. Ele é côncavo nos multiplicadores e seu subgradiente é o vetor dos resíduos das restrições no ponto de mínimo.

## A regra do passo

Um passo de subgradiente move os multiplicadores na direção do resíduo. O tamanho do passo deve diminuir ou ser normalizado em relação à lacuna estimada, caso contrário as iteradas oscilam.

## A regra de parada

O valor dual sobe em direção ao limite verdadeiro, então um pequeno aumento ao longo de várias iterações é o sinal para parar. Usam-se os melhores multiplicadores encontrados, não os últimos.

Para verificar sua compreensão, minimize sobre os inteiros, avance ao longo do resíduo e acompanhe o melhor valor dual.

A otimização por subgradiente da lagrangiana é uma busca por multiplicadores, e sua regra do passo é o único lugar onde a qualidade é decidida.
