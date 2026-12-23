# Iterações com pré-condicionamento

Um pré-condicionador é uma inversa aproximada aplicada a um sistema antes da iteração. Um bom pré-condicionador agrupa o espectro e reduz o número de iterações.

## Construção

O pré-condicionador deve ser barato de aplicar e próximo da inversa da matriz. Escalonamento diagonal, fatorações incompletas e multigrid são escolhas comuns.

## Espectro

O pré-condicionamento altera a distribuição dos autovalores do operador de iteração. O objetivo é agrupar os autovalores próximos de um.

## Compromisso

Um pré-condicionador mais forte custa mais por passo, mas precisa de menos passos. A melhor escolha minimiza o trabalho total, e não qualquer uma das contagens isoladamente.

Para verificar sua compreensão, aproxime a inversa, agrupe os autovalores e conte o trabalho por passo.

O pré-condicionamento é a diferença prática entre um método de Krylov de livro-texto e um solucionador.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, e não uma aproximação.
