# O método da restrição épsilon

O método da restrição épsilon mantém um objetivo e transforma os outros em limites. Variar os limites traça a fronteira, incluindo as partes não convexas.

## A ideia

Um objetivo é minimizado enquanto cada um dos outros objetivos é restringido abaixo de um limite. O resultado é Pareto ótimo quando o limite é justo.

## Escolha de épsilon

Um limite justo pode tornar o problema inviável. Um limite folgado retorna um ponto dominado, então a faixa útil fica entre os extremos.

## Viabilidade

Cada varredura resolve um problema com restrições, e a viabilidade é verificada antes da otimalidade. Um limite inviável é informação sobre a fronteira, e não uma falha.

Para verificar seu entendimento, fixe um objetivo, teste um limite justo e confira os limites.

O método da restrição épsilon troca uma varredura de pesos por uma sequência de resoluções com restrições.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, e não uma aproximação.
