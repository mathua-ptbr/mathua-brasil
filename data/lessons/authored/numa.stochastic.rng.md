# Geradores pseudorrandômicos

Um gerador pseudorrandômico é uma recorrência determinística cuja saída passa em testes estatísticos de aleatoriedade. Seu período e sua estrutura de correlação determinam se uma simulação é confiável.

## Congruência linear

\(x_{n+1}=(ax_n+c)\bmod m\) tem período no máximo m, e muito menor para multiplicadores ruins. Sua estrutura de baixa dimensão é visível em testes de reticulado.

## Geradores modernos

O Mersenne Twister tem período \(2^{19937}-1\) e passa na maioria dos testes, mas não é criptograficamente seguro. Geradores baseados em contador são adequados ao paralelismo e reprodutíveis.

## Semeadura

Fluxos independentes precisam de sementes comprovadamente separadas. Reutilizar uma semente entre trabalhadores paralelos correlaciona os resultados.

Para verificar seu entendimento, aplique a recorrência, indique o período do Mersenne e separe os fluxos.

Uma simulação herda todos os defeitos do fluxo que a alimenta.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
