# A condição CFL

A condição de Courant-Friedrichs-Lewy diz que um domínio de dependência numérico deve conter o físico. Para a advecção, ela limita o passo de tempo a uma travessia de célula.

## O número

Com velocidade \(c\), espaçamento \(\Delta x\) e passo \(\Delta t\), o número de Courant é \(C=c\Delta t/\Delta x\). A advecção explícita exige \(C\le 1\).

## O que significa

Um sinal pode percorrer no máximo uma célula por passo. Um passo maior deixa a informação ultrapassar o estêncil, e o esquema torna-se instável.

## Refinamento

Reduzir o espaçamento à metade reduz à metade o passo de tempo admissível, de modo que o trabalho por unidade de tempo simulado dobra em uma dimensão. Em duas dimensões, a restrição é ainda mais severa.

Para verificar seu entendimento, calcule o número de Courant, compare os domínios de dependência e reduza o espaçamento à metade.

O número de Courant compara até onde a informação viaja com até onde o estêncil alcança.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
