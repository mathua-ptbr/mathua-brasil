# A Lei da Probabilidade Total

**Lei da probabilidade total:** Se os eventos $B_1, \dots, B_n$ particionam o espaço amostral, então $P(A) = \sum P(A \mid B_i) P(B_i)$.

## Particionando o espaço amostral

Uma partição é uma família de eventos disjuntos cuja união é todo o espaço, de modo que cada resultado pertence a exatamente uma parte. O evento $A$ é, então, a união disjunta de suas partes $A \cap B_i$, e a aditividade enumerável faz com que as partes se somem. Escrever cada parte como $P(A \mid B_i)P(B_i)$ transforma essa soma em uma média ponderada das probabilidades condicionais, com as probabilidades a priori como pesos.

## Resolvido: duas caixas

Duas caixas são igualmente prováveis. A caixa um produz o evento com probabilidade três quartos e a caixa dois com probabilidade um quarto. As duas probabilidades a priori são um meio cada, então a probabilidade total é $(1/2)(3/4) + (1/2)(1/4) = 0,5$. A resposta fica exatamente entre as duas chances condicionais porque as caixas são igualmente prováveis, e probabilidades a priori desiguais a puxariam em direção à caixa mais provável.

## O denominador de Bayes

A quantidade $\sum P(E \mid H_i)P(H_i)$ é o denominador do teorema de Bayes, então a lei da probabilidade total é o que faz a posteriori sobre uma partição somar um. Calcular primeiro a probabilidade incondicional da evidência e, em seguida, dividir cada verossimilhança ponderada por ela é o caminho padrão em duas etapas das probabilidades a priori às posteriores.
