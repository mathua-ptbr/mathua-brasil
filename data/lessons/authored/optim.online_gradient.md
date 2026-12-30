# Descida do gradiente online

A descida do gradiente online dá um passo por exemplo que chega e é avaliada pelo arrependimento em relação ao melhor ponto fixo.

## Arrependimento

Depois de muitas rodadas, o arrependimento é a perda total menos a perda da melhor decisão fixa. Um arrependimento sublinear significa que a diferença média tende a zero.

## A cota

Com um passo decrescente proporcional a um sobre a raiz quadrada do número de rodadas, o arrependimento cresce como essa raiz quadrada para perdas convexas. A cota não precisa de nenhuma hipótese sobre a distribuição.

## Estático versus dinâmico

Um comparador estático é um ponto fixo. Um comparador dinâmico muda com o tempo e admite um arrependimento maior.

Para verificar sua compreensão, calcule um arrependimento, avalie um passo com raiz e escolha um comparador.

O aprendizado online muda a pergunta de convergência para arrependimento, e o cronograma de passos responde a ela.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
