# Certificados de primalidade

Um certificado de primalidade é uma prova curta de que um número é primo. Ele é verificado mais rapidamente do que o número pode ser testado desde o início.

## Certificados de Pratt

Um certificado de Pratt exibe uma raiz primitiva e fatora p menos um recursivamente. Cada fator primo vem com seu próprio certificado.

## Tamanho do certificado

O tamanho de um certificado de Pratt é governado pela fatoração de p menos um. Números cujo antecessor é suave têm certificados curtos.

## Verificação

O verificador checa a ordem da raiz primitiva e recorre aos fatores. Cada checagem é uma exponenciação modular ou uma multiplicação.

Para checar seu entendimento, exiba uma raiz primitiva, conte os fatores primos e verifique a ordem.

Um certificado transfere trabalho do verificador para o provador, e seu comprimento mede quão complicado é o antecessor de p.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
