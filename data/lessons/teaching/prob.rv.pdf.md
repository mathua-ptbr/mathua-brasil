# A Função Densidade de Probabilidade

**Densidade:** Uma variável aleatória contínua tem uma densidade $f$ com $P(a \le X \le b) = \int_a^b f(x)\,dx$ e $\int f(x)\,dx = 1$ em toda a reta.

## Probabilidade como área

Para uma variável contínua, a probabilidade é a área sob a densidade ao longo do intervalo de interesse. A densidade em si não é uma probabilidade: ela pode ultrapassar um em um intervalo curto e carrega unidades de probabilidade por unidade da variável. Apenas a sua integral tem as unidades de probabilidade, e é por isso que as duas ideias não devem ser confundidas.

## Resolvido: integrando uma densidade

Seja $X$ com densidade $f(x) = 2x$ no intervalo unitário e zero fora dele. Então $P(X \le a)$ é a integral de $2x$ de zero até $a$, que é igual a $a$ ao quadrado. Em $a = 0,5$ isso é 0,25, e em $a = 0,8$ é 0,64. A densidade integra até um em todo o intervalo, o que confirma que ela está normalizada.

## Pontos têm probabilidade zero

Se $X$ é contínua, a probabilidade de que ela seja igual a qualquer valor único é zero, porque uma integral sobre um único ponto tem largura zero. É por isso que uma densidade pode ser alterada em um número finito de pontos sem afetar nenhuma probabilidade, e por isso que os modelos contínuos enunciam intervalos em vez de valores exatos. Uma descontinuidade na densidade é inofensiva; uma massa positiva em um ponto não é permitida.
