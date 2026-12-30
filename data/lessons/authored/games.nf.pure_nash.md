# Equilíbrio de Nash em estratégias puras

Um equilíbrio de Nash em estratégias puras é um perfil de estratégias no qual nenhum jogador pode aumentar seu pagamento mudando unilateralmente de estratégia enquanto os demais permanecem fixos. Ele formaliza uma previsão autoimposta: uma vez que o perfil é esperado, a estratégia de cada jogador é ótima. Equilíbrios puros podem não existir, podem ser múltiplos ou podem coexistir com equilíbrios mistos.

## Equilíbrio de Nash como melhor resposta mútua

Em um perfil $(s_i,s_{-i})$, o jogador $i$ tem um desvio unilateral lucrativo exatamente quando algum $s_i'\ne s_i$ satisfaz $u_i(s_i',s_{-i})>u_i(s_i,s_{-i})$. Em um jogo dois por dois, o jogador das linhas tem no máximo uma linha alternativa e o jogador das colunas tem no máximo uma coluna alternativa, de modo que a contagem de desvios lucrativos em uma célula é 0, 1 ou 2. O perfil é um equilíbrio de Nash puro precisamente quando essa contagem é zero.

## Contando equilíbrios de Nash puros

Em um jogo dois por dois com pares de pagamentos $(a,e)$, $(b,f)$, $(c,g)$ e $(d,h)$, uma célula é um equilíbrio de Nash puro quando o pagamento da linha é fracamente maximal em sua coluna e o pagamento da coluna é fracamente maximal em sua linha:
$$\text{(superior esquerdo)}\iff a\ge c\ \text{e}\ e\ge f.$$
As outras três células têm condições análogas. O número total de equilíbrios puros é o número de células que satisfazem ambas as desigualdades, e pode variar de zero a quatro quando empates são permitidos.

## Pagamento de equilíbrio em estratégias dominantes

Quando a linha 1 domina estritamente a linha 2 e a coluna 1 domina estritamente a coluna 2, o único equilíbrio de Nash puro é a célula superior esquerda. O pagamento de equilíbrio do jogador das linhas é o pagamento da linha superior esquerda, obtido somando a margem de dominância da linha ao pagamento da linha inferior naquela coluna. A dominância estrita descarta qualquer outro equilíbrio puro ou misto e torna o pagamento de equilíbrio imediato.

## Definição

Um perfil de estratégias puras $s^*=(s_1^*,\dots,s_n^*)\in S$ é um equilíbrio de Nash se, para todo jogador $i$ e toda estratégia alternativa $s_i\in S_i$,
$$u_i(s_i^*,s_{-i}^*)\ge u_i(s_i,s_{-i}^*).$$
A desigualdade usa comparação fraca porque um jogador com pagamentos empatados não tem incentivo estrito para desviar. O equilíbrio é estrito se toda desigualdade é estrita para todo $s_i\ne s_i^*$.

## Dedução

Para cada coluna de uma matriz de dois jogadores, identifique a melhor resposta do jogador das linhas e marque-a. Para cada linha, identifique a melhor resposta do jogador das colunas e marque-a. Uma célula com ambas as marcas é um equilíbrio de Nash puro porque nenhum jogador pode melhorar trocando para uma linha ou coluna alternativa enquanto a outra ação é mantida fixa. Esse procedimento de marcação é exatamente a interseção das duas correspondências de melhor resposta e esgota todos os candidatos puros.

## Exemplo resolvido

No jogo
$$\begin{pmatrix}(3,3)&(0,4)\\(4,0)&(1,1)\end{pmatrix}$$
verifique a célula superior esquerda $(3,3)$: a linha 1 dá 3 contra a coluna 1, enquanto a linha 2 dá 4, então o jogador das linhas desviaria e o superior esquerdo não é um equilíbrio. No inferior esquerdo $(4,0)$, a linha 2 é a melhor contra a coluna 1, pois $4>3$, mas o jogador das colunas prefere a coluna 2, pois $1>0$, então também não é um equilíbrio. No inferior direito $(1,1)$, a linha 2 é a melhor, pois $1>0$, e a coluna 2 é a melhor, pois $1>0$, então o inferior direito é o único equilíbrio de Nash puro, com pagamento 1 para cada jogador.

## Contraexemplo

Um jogo não precisa ter um equilíbrio de Nash puro. No jogo de par ou ímpar
$$\begin{pmatrix}(1,-1)&(-1,1)\\(-1,1)&(1,-1)\end{pmatrix}$$
se o jogador das linhas escolhe a linha 1, o jogador das colunas prefere a coluna 2; se o jogador das colunas escolhe a coluna 2, o jogador das linhas prefere a linha 2; e continuando ao redor das quatro células produz-se um ciclo sem célula fixa. É por isso que estratégias mistas são necessárias, mesmo que o jogo seja finito.

### Erro comum

Os estudantes frequentemente chamam uma célula de equilíbrio de Nash quando um jogador não tem desvio lucrativo, mas o outro tem, ou tratam um empate fraco como desvio lucrativo. Verifique ambos os jogadores independentemente no mesmo perfil e lembre-se de que igualdade de pagamentos significa que nenhum desvio é lucrativo.

## Conceitos relacionados

Esta aula se baseia em Correspondências de melhor resposta. Ela fornece a base para Estratégias mistas e pagamentos esperados, Jogos potenciais e equilíbrios de congestionamento, Equilíbrio de Nash perfeito em subjogos e Estratégias evolutivamente estáveis.
