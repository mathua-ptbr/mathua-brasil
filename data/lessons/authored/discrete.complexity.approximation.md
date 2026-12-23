# Algoritmos de aproximação

Um algoritmo de aproximação retorna uma solução viável cujo valor está dentro de um fator comprovado do ótimo. O fator é o preço pago pelo tempo de execução polinomial em um problema difícil.

## A razão

Para minimização, uma \(\rho\)-aproximação satisfaz \(\mathrm{cost}\le\rho\cdot\mathrm{OPT}\). Para maximização, a desigualdade se inverte.

## Esquemas

Um PTAS atinge razão \(1+\epsilon\) em tempo polinomial no tamanho da entrada para \(\epsilon\) fixo. Um FPTAS é, adicionalmente, polinomial em \(1/\epsilon\).

## Dificuldade de aproximação

Alguns problemas não admitem aproximação com fator constante a menos que P seja igual a NP. O teorema PCP fornece muitos desses limiares.

Para verificar sua compreensão, compare com o ótimo, fixe epsilon e nomeie o limiar.

A aproximação é um contrato: uma razão comprovada em tempo polinomial. A razão é uma promessa de pior caso, não uma observação de caso médio.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
