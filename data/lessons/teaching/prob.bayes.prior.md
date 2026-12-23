# Teorema de Bayes com Priori

**Teorema de Bayes:** Para uma hipótese $H$ e uma evidência $E$ com probabilidade positiva, $P(H \mid E) = P(E \mid H)P(H)/P(E)$. O fator $P(H)$ é a priori e o resultado é a posteriori.

## Priori, verossimilhança, posteriori

A priori codifica o que se acredita antes da evidência. A verossimilhança $P(E \mid H)$ diz quão bem a hipótese explica a evidência. O teorema de Bayes as combina na posteriori, a crença revisada. O denominador $P(E)$ é a probabilidade total da evidência, calculada somando a verossimilhança vezes a priori sobre as hipóteses possíveis.

## Resolvido: duas caixas

Duas caixas são igualmente prováveis. A caixa um contém três bolinhas vermelhas de quatro, a caixa dois contém uma de quatro. Uma bolinha vermelha é retirada. As duas prioris iguais se cancelam, então a posteriori para a caixa um é $(3/4)/((3/4) + (1/4)) = 3/4$. A evidência deslocou a crença de um meio para três quartos.

## A lei da probabilidade total

O denominador do teorema de Bayes é a lei da probabilidade total: se as hipóteses particionam o espaço, então $P(E)$ é a soma de $P(E \mid H_i)P(H_i)$ sobre a partição. Essa identidade transforma uma probabilidade incondicional difícil em uma média ponderada de probabilidades condicionais fáceis, e é a razão pela qual a posteriori sobre uma partição soma automaticamente um.
