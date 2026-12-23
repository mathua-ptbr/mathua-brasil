# Autoespaços e Multiplicidade Algébrica

Um autovalor nos diz que algum vetor não nulo é apenas esticado por uma matriz. O conjunto de todos esses vetores, junto com o zero, é um subespaço. Seu tamanho mede quanto do espaço o autovalor realmente controla.

## O Autoespaço de um Autovalor

Para um autovalor $\lambda$ de $A$, o autoespaço é

$$E_\lambda = \ker(A - \lambda I).$$

Ele contém o vetor nulo e todo autovetor associado a $\lambda$. Como é um núcleo, é um subespaço. Resolver $(A - \lambda I)x = 0$ fornece uma base, e o número de variáveis livres é a sua dimensão.

## Multiplicidade Geométrica

A multiplicidade geométrica de $\lambda$ é $\dim E_\lambda$, equivalentemente $n - \operatorname{rank}(A - \lambda I)$. É o número de autovetores independentes disponíveis para esse autovalor. É sempre pelo menos um quando $\lambda$ é um autovalor.

## Multiplicidade Algébrica versus Geométrica

A multiplicidade algébrica é a potência de $(t - \lambda)$ no polinômio característico. A multiplicidade geométrica nunca pode excedê-la. Uma matriz é diagonalizável exatamente quando as multiplicidades geométricas somam $n$, o que acontece exatamente quando todo autovalor tem multiplicidade geométrica igual à sua multiplicidade algébrica.
