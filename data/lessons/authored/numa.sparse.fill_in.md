# Preenchimento

A eliminação em uma matriz esparsa cria entradas não nulas onde o original tinha zeros. Esse preenchimento, e não a esparsidade original, decide o custo de uma fatoração esparsa.

## De onde ele vem

Eliminar um pivô acopla cada par de seus vizinhos restantes. Um pivô com muitos vizinhos, portanto, transforma um bloco esparso em denso.

## Contando-o

Os fatores contêm mais entradas do que a matriz original. O preenchimento é a contagem de entradas dos fatores menos a contagem de entradas não nulas original, e depende da ordem de eliminação.

## Controle

Heurísticas de ordenação e fatoração simbólica preveem o preenchimento antes de qualquer trabalho em ponto flutuante. Uma boa ordem pode mudar o custo em ordens de magnitude.

Para verificar seu entendimento, elimine um pivô, conte as entradas dos fatores e preveja o preenchimento simbolicamente.

O preenchimento é o custo oculto que separa um método esparso de um método denso.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
