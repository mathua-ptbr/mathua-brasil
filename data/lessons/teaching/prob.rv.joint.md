# Funções de Probabilidade Conjunta

**Função de probabilidade conjunta:** para duas variáveis aleatórias discretas, $p(x, y) = P(X = x, Y = y)$; as probabilidades são não negativas e somam um sobre todos os pares.

## Probabilidades sobre pares

O suporte de uma distribuição conjunta é o conjunto de pares com probabilidade positiva, e as probabilidades sobre esse suporte somam um. Uma função de probabilidade conjunta é o análogo discreto de uma densidade bidimensional, e é o objeto a partir do qual se responde a toda pergunta sobre o par. Uma tabela com linhas indexadas por $x$ e colunas por $y$ é a forma usual de exibi-la.

## Resolvido: normalizando uma tabela

Uma função de probabilidade conjunta sobre os quatro pares de zero a um é proporcional aos pesos um, dois, três e quatro. Os pesos somam dez, então o par com peso três carrega probabilidade $3/10 = 0{,}3$. Dividir cada peso pelo total é a mesma normalização que uma função de probabilidade de uma variável precisa, aplicada célula por célula.

## Marginais e independência

Somar as probabilidades conjuntas sobre todos os valores de $y$ fornece a função de probabilidade marginal de $X$, e a soma simétrica fornece a de $Y$. As duas variáveis são independentes exatamente quando a conjunta se fatora no produto das marginais para todo par. Uma tabela conjunta, portanto, mostra dependência como um afastamento do produto de seus próprios totais de linha e coluna.
