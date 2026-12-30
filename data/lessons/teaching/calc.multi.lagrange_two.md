# Multiplicadores de Lagrange com Duas Restrições

**Duas restrições:** introduz-se um multiplicador por restrição, de modo que o gradiente da função objetivo pertence ao plano gerado pelos dois gradientes das restrições em um extremo.

## O sistema de equações

Para extremar uma função sujeita a duas restrições, o gradiente da função objetivo é igualado a um múltiplo do gradiente da primeira restrição mais outro múltiplo do gradiente da segunda. Juntamente com as duas equações de restrição propriamente ditas, isso fornece tantas equações quantas são as incógnitas: as coordenadas e os dois multiplicadores. O significado geométrico é que o gradiente da função objetivo pertence ao plano gerado pelos dois gradientes das restrições, de modo que nenhum pequeno deslocamento que mantenha ambas as restrições satisfeitas pode aumentar o valor da função objetivo.

## A geometria de duas restrições

Duas restrições suaves recortam uma curva, e um pequeno movimento ao longo dessa curva é tangente a ambas as superfícies de restrição, portanto é perpendicular aos dois gradientes das restrições. Em um extremo, a derivada direcional da função objetivo ao longo de cada uma dessas tangentes deve se anular, o que ocorre exatamente quando o gradiente da função objetivo é uma combinação dos dois gradientes das restrições. Se os dois gradientes das restrições forem paralelos, as restrições são degeneradas nesse ponto e o método deve ser aplicado sobre um conjunto menor; este é o análogo de uma derivada que se anula no caso de uma única restrição.

## Resolvendo e verificando

Resolver o sistema geralmente significa eliminar primeiro os multiplicadores e depois as restrições, ou usar os multiplicadores para expressar as coordenadas em termos deles. Toda solução do sistema é um candidato, e os extremos são encontrados entre os candidatos, incluindo quaisquer pontos em que os gradientes das restrições sejam degenerados. Quando o conjunto com restrições é compacto, a função objetivo atinge seus extremos, de modo que a lista de candidatos é finita e a comparação é direta, exatamente como na otimização sem restrições.
