# Tolerâncias de descarte

Uma fatoração incompleta mantém apenas as entradas que passam por uma tolerância de descarte, trocando exatidão por esparsidade. O resultado é aplicado como pré-condicionador em vez de ser resolvido exatamente.

## LU incompleta

A ILU sem preenchimento mantém exatamente o padrão da matriz original. A ILU com tolerância de descarte mantém as entradas maiores que um limiar e descarta o restante.

## Efeito na convergência

Uma tolerância mais frouxa produz um fator mais esparso e um pré-condicionador pior. O número de iterações aumenta enquanto o custo por passo diminui.

## Estabilidade

Descartar entradas pode tornar a fatoração instável, então a diagonal é deslocada quando um pivô se torna pequeno demais. O deslocamento é reduzido à medida que a iteração avança.

Para verificar seu entendimento, mantenha o padrão original, troque preenchimento por iterações e detecte um pivô pequeno.

Cada entrada descartada é uma economia de memória paga em número de iterações.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
