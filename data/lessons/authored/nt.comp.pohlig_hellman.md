# O algoritmo de Pohlig-Hellman

Pohlig-Hellman resolve um logaritmo discreto um fator primo da ordem do grupo por vez. Uma ordem de grupo suave torna o problema fácil.

## A redução

O expoente é recuperado módulo cada potência de primo que divide a ordem do grupo. O teorema chinês dos restos então combina os resíduos.

## O custo

O trabalho é dominado pelo maior fator primo, não pela ordem completa. Uma ordem de grupo com apenas fatores pequenos oferece quase nenhuma segurança.

## A defesa

Grupos criptográficos são escolhidos com um fator primo grande em sua ordem. Essa escolha força o maior subproblema a permanecer difícil.

Para verificar seu entendimento, fatore a ordem, encontre o maior fator e escolha um fator primo grande.

Pohlig-Hellman explora a fatoração da ordem do grupo, e é por isso que a geração de chaves insiste em um fator primo grande.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
