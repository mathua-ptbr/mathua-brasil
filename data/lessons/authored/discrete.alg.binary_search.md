# Busca binária

A busca binária divide um intervalo ordenado pela metade após cada comparação. Ela encontra uma chave em tempo logarítmico, desde que seja mantido o invariante de que a chave só pode estar dentro do intervalo.

## A divisão pela metade

Compare a chave com o elemento do meio. Uma comparação descarta metade do intervalo restante, de modo que o comprimento do intervalo segue uma progressão geométrica.

## O invariante

A cada passo, a chave, se estiver presente, está entre os limites inferior e superior, inclusive. O laço para quando os limites se cruzam, que é o caso de não encontrada.

## Passos logarítmicos

Após \(k\) comparações, restam no máximo \(n/2^k\) candidatos, então o laço executa no máximo \(\lceil\log_2 n\rceil\) vezes.

Para verificar seu entendimento, compare com o elemento do meio, declare o invariante dos limites e divida a contagem de candidatos pela metade.

A busca binária é o exemplo canônico de um algoritmo cuja correção se apoia em um invariante, e não apenas no código. Erros de um a mais ou a menos nos limites são a falha habitual.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem das operações, não uma aproximação.
