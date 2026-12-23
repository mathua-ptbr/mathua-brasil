# Fatores de crescimento

O fator de crescimento da eliminação de Gauss é a maior razão entre multiplicadores produzida durante a fatoração. Ele controla o tamanho do erro reverso.

## Definição

Em cada etapa da eliminação, compare a maior entrada da submatriz restante com a maior entrada da matriz original. A razão máxima é o fator de crescimento.

## Limite

Sem pivoteamento, o fator de crescimento pode chegar a dois elevado a n menos um. O pivoteamento parcial mantém os multiplicadores limitados, mas não limita o crescimento em teoria.

## Prática

Um crescimento grande é raro para matrizes aleatórias, mas pode ser construído. O limite é o pior caso, não uma estimativa típica.

Para verificar sua compreensão, acompanhe o máximo da submatriz, calcule dois elevado a n menos um e amostre matrizes aleatórias.

O crescimento mede o quanto a eliminação amplifica as entradas, e o pivoteamento é o controle usual.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
