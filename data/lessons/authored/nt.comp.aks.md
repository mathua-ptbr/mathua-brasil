# O teste de primalidade AKS

O teste AKS decide a primalidade em tempo polinomial determinístico. Ele substitui bases aleatórias por uma identidade entre polinômios.

## A identidade

Um número n é primo exatamente quando o polinômio X mais a elevado a n é congruente a X elevado a n mais a módulo n para todo a em um intervalo limitado.

## O módulo

O teste funciona módulo X elevado a r menos um para um r escolhido com cuidado. A escolha de r mantém o grau do polinômio pequeno e o número de verificações limitado.

## O custo

A análise original forneceu uma sexta potência do logaritmo. Trabalhos posteriores reduziram o expoente, mas o teste continua mais lento do que os métodos probabilísticos na prática.

Para verificar seu entendimento, eleve o polinômio, escolha r e declare o expoente.

AKS é uma prova de que a primalidade está em tempo polinomial determinístico, e sua identidade polinomial é o certificado de que a aleatoriedade é desnecessária.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
