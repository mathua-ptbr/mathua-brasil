# O teorema da hierarquia de tempo

O teorema da hierarquia de tempo diz que mais tempo compra estritamente mais problemas: se \(f\) é construtível em tempo e cresce suficientemente rápido, então \(\mathrm{DTIME}(f(n))\) é um subconjunto próprio de \(\mathrm{DTIME}(f(n)\log f(n))\).

## Diagonalização

Enumere as máquinas e defina uma linguagem que discorda da máquina \(i\) na entrada \(i\). A discordância é construída de propósito, então nenhuma máquina da classe decide a linguagem.

## Construtibilidade em tempo

O limite deve ser computável dentro do tempo que ele nomeia, caso contrário a máquina que simula não consegue orçar seus passos.

## Consequências

\(\mathrm{P}\ne\mathrm{EXP}\) segue imediatamente. O teorema não separa P de NP porque não se sabe se a diferença entre eles é suficientemente grande.

Para verificar sua compreensão, enumere as máquinas, simule dentro do limite e separe P de EXP.

O teorema da hierarquia é o argumento diagonal aplicado ao tempo de execução. Ele prova a separação por construção, e não por conjectura.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
