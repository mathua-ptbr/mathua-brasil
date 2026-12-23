# PSPACE

PSPACE é a classe dos problemas que uma máquina de Turing consegue resolver usando uma quantidade polinomial de células de fita. As fórmulas booleanas quantificadas são o seu problema completo padrão.

## Espaço polinomial

A máquina pode executar por tempo exponencial, mas não pode tocar mais do que um número polinomial de células. O reúso torna isso generoso.

## Completude do QBF

Calcular o valor de uma fórmula booleana quantificada com quantificadores alternados está em PSPACE e é PSPACE-completo sob reduções polinomiais.

## Inclusões

\(\mathrm{NP}\subseteq\mathrm{PSPACE}\subseteq\mathrm{EXP}\). Acredita-se que ambas as inclusões sejam estritas, e não se sabe se nenhuma delas é estrita.

Para verificar sua compreensão, limite a fita, leia os quantificadores e coloque NP dentro.

PSPACE captura jogos com tabuleiro de tamanho polinomial, porque uma estratégia vencedora é uma fórmula quantificada. O espaço, e não o tempo, é o recurso que torna essa classe natural.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
