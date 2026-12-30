# Somas de verificação modulares

Uma soma de verificação acrescenta um dígito que faz uma soma ponderada se anular módulo um número pequeno. O módulo captura erros de um único dígito e muitas transposições.

## ISBN-10

Os dez dígitos são ponderados de dez até um, e o total é zero módulo onze. O dígito final é escolhido para satisfazer essa congruência.

## ISBN-13

Os treze dígitos alternam pesos um e três, e o total é zero módulo dez. Os pesos alternados capturam transposições adjacentes.

## A verificação de Luhn

O algoritmo de Luhn dobra cada segundo dígito a partir da direita e subtrai nove quando o resultado ultrapassa nove. O dígito verificador faz o total ser zero módulo dez.

Para verificar seu entendimento, pondere os dígitos, alterne um e três e dobre dígitos alternados.

Uma soma de verificação é uma congruência, e seu poder de detecção de erros vem da escolha de pesos que separam os erros que ela precisa capturar.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
