# Multigrid

O multigrid ataca o erro suave em uma malha grossa e o erro oscilatório na malha fina. Um ciclo reduz o erro em todas as frequências, de modo que o número de iterações quase não cresce com o tamanho da malha.

## Suavização

Algumas varreduras de Jacobi ou Gauss-Seidel removem rapidamente o erro de alta frequência. O erro restante é suave e pode ser representado em uma malha mais grossa.

## O ciclo

A restrição transfere o resíduo para baixo, uma solução grossa o corrige e a prolongação interpola a correção de volta. O ciclo V visita cada nível uma vez.

## Complexidade

Com o engrossamento geométrico, o número de níveis é \(\log_2 n\) e o trabalho por ciclo é proporcional ao número de incógnitas. Isso é ótimo para um solucionador linear.

Para verificar seu entendimento, amorteça as altas frequências, restrinja o resíduo e conte os níveis.

O multigrid é o método raro cujo custo por incógnita não cresce com a malha.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
