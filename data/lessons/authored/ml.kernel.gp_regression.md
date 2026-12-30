# Regressão por processo gaussiano

A regressão por processo gaussiano é a regressão linear bayesiana em um espaço de características fixado por um kernel. A média a posteriori é uma combinação ponderada pelo kernel dos alvos observados.

## A média a posteriori

A média em um ponto de teste é \(k_*^T(K+\sigma^2 I)^{-1}y\). O vetor \(k_*\) contém os valores do kernel entre o ponto de teste e as entradas de treinamento.

## A variância a posteriori

A variância é a variância a priori menos uma forma quadrática no mesmo vetor de kernel. Ela cai até o nível de ruído em uma entrada observada.

## A verossimilhança marginal

O logaritmo da verossimilhança marginal tem um termo de ajuste, um termo de complexidade e uma constante. Maximizá-lo ajusta os hiperparâmetros do kernel.

Para verificar sua compreensão, construa o vetor de kernel, subtraia a forma quadrática e nomeie os três termos.

A regressão por processo gaussiano é a regressão ridge com kernel e uma variância calibrada.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
