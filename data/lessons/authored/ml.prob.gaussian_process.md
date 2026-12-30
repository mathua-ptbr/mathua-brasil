# Priors de processos gaussianos

Um processo gaussiano coloca uma distribuição gaussiana conjunta sobre os valores da função em todo conjunto finito de entradas. O kernel fixa a covariância, de modo que condicionar às observações fornece uma posterior sobre funções, em vez de um único ajuste.

## A matriz de covariância

Com \(n\) entradas observadas, a matriz de covariância tem \(n^2\) entradas. A simetria deixa \(n(n+1)/2\) entradas independentes antes de o ruído ser adicionado.

## Predição a posteriori

A média a posteriori em uma nova entrada é uma combinação ponderada dos valores observados. Os pesos vêm do kernel entre a nova entrada e cada observação.

## O termo de ruído

Adicionar variância de ruído \(\sigma^2\) à diagonal torna a matriz positiva definida. Sem esse termo, a matriz pode ser singular quando duas entradas coincidem.

Para verificar seu entendimento, conte as entradas da covariância, conte os pesos e adicione o termo da diagonal.

Um processo gaussiano é um prior sobre funções, e o condicionamento é a atualização.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem das operações, não uma aproximação.
