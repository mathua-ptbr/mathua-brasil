# Estratégias mistas e pagamentos esperados

Uma estratégia mista atribui uma distribuição de probabilidade sobre as estratégias puras de um jogador. Misturar torna os oponentes indiferentes, protege contra exploração e garante a existência de equilíbrio em jogos finitos. Calcular o valor de um perfil misto exige multiplicar a probabilidade de cada perfil puro pelo seu pagamento e somar, usando a linearidade das esperanças.

## Pagamento esperado de uma estratégia mista

Se o jogador da linha escolhe a linha 1 com probabilidade $p/100$ e a linha 2 com probabilidade $1-p/100$, e os pagamentos contra a coluna escolhida pelo oponente são $a_1$ e $a_2$, o pagamento esperado é
$$E=\frac{p}{100}a_1+\left(1-\frac{p}{100}\right)a_2.$$
Por exemplo, se $p=40$, $a_1=100$ e $a_2=50$, então $E=0,4(100)+0,6(50)=70$. Apenas os pagamentos da coluna escolhida importam, pois a ação do oponente está fixada.

## Misturar contra um oponente que também mistura

Quando ambos os jogadores misturam, o pagamento esperado do jogador da linha é a soma sobre as quatro células do produto das duas probabilidades pelo pagamento da célula:
$$E=\frac{pq}{10^4}a_{11}+\frac{p(100-q)}{10^4}a_{12}+\frac{(100-p)q}{10^4}a_{21}+\frac{(100-p)(100-q)}{10^4}a_{22},$$
em que $p$ e $q$ são porcentagens. Por exemplo, com $p=q=50$ e todos os quatro pagamentos iguais a 100, cada célula tem probabilidade $1/4$ e o pagamento esperado é 100. A fórmula é a esperança bilinear de um perfil misto de dois jogadores.

## Mistura uniforme e pagamentos médios

A mistura uniforme sobre $n$ estratégias puras coloca probabilidade $1/n$ em cada uma. Se os pagamentos dessas estratégias contra uma coluna fixa do oponente formam uma progressão aritmética com primeiro termo $a$ e razão $b$, a média é
$$E=a+\frac{b(n-1)}{2}.$$
Por exemplo, com $a=10$, $b=4$ e $n=6$, os pagamentos são 10, 14, 18, 22, 26, 30 e a média é 20. A mistura uniforme costuma ser uma estratégia de segurança em jogos simétricos de soma zero, mas nem sempre é ótima contra um oponente que não mistura uniformemente.

## Definição

Para um conjunto finito de estratégias $S_i$ com $|S_i|=m$, uma estratégia mista do jogador $i$ é um vetor $\sigma_i=(\sigma_i(s_i))_{s_i\in S_i}$ com $\sigma_i(s_i)\ge0$ e $\sum_{s_i}\sigma_i(s_i)=1$, um elemento do simplex $\Delta(S_i)$. O suporte de $\sigma_i$ é $\{s_i:\sigma_i(s_i)>0\}$. Contra um perfil $\sigma=(\sigma_i)_{i\in N}$, o pagamento esperado do jogador $i$ é
$$U_i(\sigma)=\sum_{s\in S}\left(\prod_{j\in N}\sigma_j(s_j)\right)u_i(s).$$

## Dedução

A independência das randomizações dos jogadores significa que a probabilidade de um perfil puro $s$ é o produto $\prod_j\sigma_j(s_j)$. Agrupar a soma sobre os perfis puros pela estratégia pura do próprio jogador $i$ mostra que $U_i(\sigma)=\sum_{s_i}\sigma_i(s_i)\sum_{s_{-i}}\sigma_{-i}(s_{-i})u_i(s_i,s_{-i})$. Assim, o pagamento esperado de uma estratégia mista é uma média ponderada dos pagamentos esperados das estratégias puras, de modo que uma estratégia pura com pagamento esperado máximo é sempre pelo menos tão boa quanto qualquer mistura.

## Exemplo resolvido

Um jogador da linha mistura entre as linhas com matriz de pagamentos
$$\begin{pmatrix}10&0\\2&6\end{pmatrix}.$$
Se o jogador da coluna joga a coluna 1 com probabilidade 30 por cento, então a linha 1 rende $0,3(10)+0,7(0)=3$ e a linha 2 rende $0,3(2)+0,7(6)=4,8$, de modo que a linha 2 rende mais contra essa mistura de colunas. Se, em vez disso, o jogador da linha misturar uniformemente entre as duas linhas contra a coluna 1, o pagamento esperado é $(10+2)/2=6$. Contra a coluna 2, com a mesma mistura uniforme, é $(0+6)/2=3$, de modo que o pagamento esperado global sob uma mistura 50-50 de colunas é $(6+3)/2=4,5$.

## Contraexemplo

Misturar nem sempre melhora o pagamento contra um oponente puro fixo. No exemplo acima, contra a coluna 1, a linha 2 pura rende 2, que é menos do que os 10 da linha 1 pura, e qualquer mistura coloca peso no pagamento menor e fica abaixo de 10. Misturar é valioso porque altera os incentivos do oponente, não porque a média por si só aumente os pagamentos.

### Erro comum

Um erro comum é calcular a média dos pagamentos das linhas sem ponderar pelas probabilidades do oponente, ou usar a porcentagem como fração de um sem dividir por 100. Sempre escreva os pesos da mistura como probabilidades que somam um e multiplique de forma independente para ambos os jogadores.

## Conceitos relacionados

Esta aula se apoia em Equilíbrio de Nash em estratégias puras e na Lei da esperança total. Ela fornece a base para o Princípio da indiferença e a enumeração de suportes, a Memória perfeita e o teorema da equivalência de Kuhn, os Jogos bayesianos e tipos privados e a Equação do replicador para jogos evolutivos.
