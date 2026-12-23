# Distribuição binomial negativa

A distribuição binomial negativa conta os ensaios necessários para atingir um número fixo de sucessos. É a extensão natural da distribuição geométrica, que espera por um sucesso, e aparece sempre que um processo é repetido até que uma cota seja atingida. Os dois parâmetros são a probabilidade de sucesso \(p\) e o número exigido de sucessos \(r\).

## Ensaios até r sucessos

Seja \(X\) o número total de ensaios, incluindo o sucesso final, necessários para obter \(r\) sucessos. O último ensaio deve ser um sucesso, e os \(r-1\) sucessos restantes são distribuídos entre os primeiros \(k-1\) ensaios. Essa contagem fornece

\[
P(X = k) = \binom{k-1}{r-1} p^r (1-p)^{k-r}, \qquad k = r, r+1, r+2, \dots
\]

O coeficiente binomial conta os arranjos dos sucessos anteriores. O fator \(p^r\) responde pelos \(r\) sucessos, e \((1-p)^{k-r}\) responde pelas falhas. Toda sequência com as mesmas contagens tem a mesma probabilidade, e é por isso que contar sequências é suficiente.

O suporte começa em \(r\). Menos de \(r\) ensaios não podem conter \(r\) sucessos, então a probabilidade é zero nesses casos. A distribuição é assimétrica à direita, e a assimetria é mais forte quando \(p\) é pequeno.

## A probabilidade de uma dada contagem de ensaios

Para calcular a fórmula, primeiro identifique o último ensaio como um sucesso. Em seguida, escolha as posições dos outros \(r-1\) sucessos entre as primeiras \(k-1\) posições. Por exemplo, com \(r = 2\), \(k = 4\) e \(p = 1/2\), há \(\binom{3}{1} = 3\) arranjos do primeiro sucesso entre os três primeiros ensaios. Cada arranjo tem probabilidade \((1/2)^4 = 1/16\), então o total é \(3/16\).

Manter a resposta como uma fração exata evita o arredondamento que faz duas probabilidades próximas parecerem iguais. O denominador é uma potência do denominador da probabilidade de sucesso, e o numerador é um produto de um coeficiente binomial e uma potência da probabilidade de falha. Reduzir a fração é o passo final, não uma mudança de valor.

A fórmula também funciona quando \(r = 1\). Nesse caso, o coeficiente binomial é um, o último ensaio é o único sucesso, e o resultado é a distribuição geométrica sobre o número de ensaios.

## Média e falhas

O número esperado de ensaios é

\[
E[X] = \frac{r}{p}.
\]

Se cada ensaio tem probabilidade de sucesso \(1/5\) e três sucessos são exigidos, a contagem esperada é \(3 \times 5 = 15\) ensaios. O número esperado de falhas antes do \(r\)-ésimo sucesso é a contagem esperada de ensaios menos os próprios \(r\) sucessos:

\[
E[X - r] = \frac{r(1-p)}{p} = r\left(\frac{1}{p} - 1\right).
\]

A forma em termos de falhas costuma ser mais natural nas aplicações. Um inspetor de qualidade que precisa de três peças aceitáveis espera \(r(1-p)/p\) rejeições antes de completar a cota, e esse número pode ser muito maior que \(r\) quando \(p\) é pequeno. A variância é \(r(1-p)/p^2\), que cresce rapidamente à medida que \(p\) diminui, de modo que o tempo de espera se torna menos previsível conforme o sucesso se torna mais raro.
