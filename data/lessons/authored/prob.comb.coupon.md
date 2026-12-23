# O colecionador de cupons

O colecionador de cupons coleta um entre \(n\) cupons igualmente prováveis por retirada. O tempo esperado para completar o conjunto cresce como \(n\log n\).

## Tempo esperado

O tempo de espera pelo \(k\)-ésimo cupom novo é geométrico com probabilidade de sucesso \((n-k+1)/n\), então as esperanças somam \(nH_n\).

## Cauda

A concentração em torno da soma harmônica decorre da independência dos tempos de espera.

## Variantes

Probabilidades desiguais dos cupons mudam as constantes, mas não a ordem logarítmica.

Para verificar seu entendimento, espere por um cupom novo, use independência e probabilidades desiguais.

Coletar todos os cupons leva cerca de n log n retiradas.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
