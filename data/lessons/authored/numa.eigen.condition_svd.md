# Condicionamento a partir de valores singulares

O número de condição na norma 2 é a razão entre o maior e o menor valor singular. Ele mede o quanto um erro relativo nos dados pode crescer na solução.

## Definição

\(\kappa_2(A)=\sigma_{\max}/\sigma_{\min}\) para uma matriz invertível. Uma matriz singular tem número de condição infinito.

## Cota de erro

Uma perturbação relativa de tamanho \(\epsilon\) em \(A\) pode alterar a solução de \(Ax=b\) em cerca de \(\kappa_2(A)\epsilon\). A cota é justa para alguns lados direitos.

## Interpretando a razão

Um número de condição próximo de um significa bem condicionado. Cada fator de dez acrescenta aproximadamente um dígito decimal perdido na resposta.

Para verificar seu entendimento, forme a razão, perturbe a matriz e interprete uma razão pequena.

A razão de valores singulares é a medida honesta de quanto uma resposta pode se desviar.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
