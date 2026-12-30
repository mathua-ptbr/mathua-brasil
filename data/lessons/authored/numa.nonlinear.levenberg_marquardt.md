# Levenberg-Marquardt

O Levenberg-Marquardt interpola entre Gauss-Newton e a descida do gradiente ao adicionar um termo de amortecimento às equações normais. É um método padrão para mínimos quadrados não lineares.

## O sistema

Resolva \((J^{T}J+\lambda I)s=-J^{T}r\). Quando \(\lambda\to 0\), o passo se aproxima de Gauss-Newton; quando \(\lambda\to\infty\), ele se aproxima de um passo curto de gradiente.

## Atualização do amortecimento

Um passo bem-sucedido reduz lambda, geralmente por um fator de dez; um passo malsucedido o aumenta pelo mesmo fator. O amortecimento se adapta à linearidade local.

## Custo

Cada passo de teste exige uma resolução linear com a mesma matriz mais um deslocamento diagonal. Fatorar a matriz normal uma vez por valor de amortecimento é o custo dominante.

Para verificar seu entendimento, adicione o termo de amortecimento, reduza após o sucesso e fatore uma vez por lambda.

O parâmetro de amortecimento é um ajuste entre velocidade e segurança.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a convergir, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
