# Baby-step giant-step

O método baby-step giant-step resolve um logaritmo discreto trocando memória por tempo. Ele se encontra no meio, na raiz quadrada da ordem do grupo.

## A divisão

Escreva o expoente desconhecido como i m mais j, em que m é o teto da raiz quadrada da ordem. A equação separa as duas incógnitas.

## As tabelas

Os baby steps armazenam pequenas potências em uma tabela. Os giant steps multiplicam pelo inverso do gerador elevado a m e procuram uma correspondência.

## O custo

Tanto o tempo quanto a memória são proporcionais à raiz quadrada da ordem. Essa raiz quadrada é a referência pela qual todo método de logaritmo discreto é medido.

Para verificar seu entendimento, calcule a raiz quadrada, construa os baby steps e conte o tempo.

O baby-step giant-step é uma busca de encontro no meio, e a raiz quadrada em seu nome é o número de entradas de cada lado.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
