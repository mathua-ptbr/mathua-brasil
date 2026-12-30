# Equilíbrio correlacionado e restrições lineares

Um equilíbrio correlacionado permite que um mediador recomende ações de acordo com uma distribuição conjunta sobre perfis. Os jogadores atualizam suas crenças a partir da própria recomendação e obedecem se seguir a recomendação for uma melhor resposta. O conjunto dos equilíbrios correlacionados é definido por restrições lineares de incentivo, de modo que pode ser calculado por programação linear e contém todo equilíbrio de Nash.

## Distribuições correlacionadas sobre resultados

Um mediador escolhe uma distribuição de probabilidade $p$ sobre perfis de estratégias com $p(s)\ge0$ e $\sum_s p(s)=1$. Em um jogo dois por dois, as quatro probabilidades $p_{11},p_{12},p_{21},p_{22}$ somam 100 por cento, então, se três são conhecidas, a quarta é $100-p_{11}-p_{12}-p_{21}$. Por exemplo, probabilidades de 20, 30 e 15 por cento deixam 35 por cento para o resultado restante. A distribuição pode atribuir probabilidade positiva a perfis que não são equilíbrios de Nash.

## Restrições de obediência

Para o jogador $i$ e a recomendação $s_i$, obedecer significa que seguir a recomendação fornece um pagamento esperado condicional pelo menos tão grande quanto desviar para qualquer alternativa $s_i'$:
$$\sum_{s_{-i}}p(s_i,s_{-i})\bigl(u_i(s_i,s_{-i})-u_i(s_i',s_{-i})\bigr)\ge0.$$
Em um jogo com $n$ jogadores e $m$ ações por jogador, há $m$ recomendações para cada jogador e $m-1$ desvios por recomendação, portanto $nm(m-1)$ restrições de incentivo no total. Para dois jogadores com duas ações cada, a contagem é $2\cdot2\cdot1=4$.

## Pagamento de equilíbrio sob um mediador

Uma vez fixada uma distribuição correlacionada, o pagamento esperado do jogador $i$ é a média dos pagamentos ponderada pelas probabilidades sobre todos os perfis:
$$E[u_i]=\sum_{(s_i,s_{-i})}p(s_i,s_{-i})u_i(s_i,s_{-i}).$$
Por exemplo, se os quatro resultados de um jogador de linha ocorrem com probabilidades de 25, 25, 25 e 25 por cento e pagamentos 100, 200, 300 e 400, o pagamento esperado é $(2500+5000+7500+10000)/100=250$. O equilíbrio correlacionado pode melhorar o pagamento de todos os jogadores em relação ao equilíbrio de Nash ao coordenar as recomendações.

## Definição

Seja $G$ um jogo finito na forma normal. Um equilíbrio correlacionado é uma distribuição de probabilidade $p\in\Delta(S)$ sobre perfis puros tal que, para todo jogador $i$, toda recomendação $s_i$ no suporte da marginal de $p$ sobre o jogador $i$ e toda alternativa $s_i'\in S_i$,
$$\sum_{s_{-i}}p(s_i,s_{-i})\bigl(u_i(s_i,s_{-i})-u_i(s_i',s_{-i})\bigr)\ge0.$$
A linearidade dessas desigualdades em $p$ faz do conjunto dos equilíbrios correlacionados um politopo convexo.

## Dedução

Condicione ao jogador $i$ receber a recomendação $s_i$. Pela regra de Bayes, a distribuição condicional sobre os demais é $p(s_{-i}\mid s_i)=p(s_i,s_{-i})/\Pr(s_i)$ quando $\Pr(s_i)>0$. Obedecer fornece o pagamento esperado condicional $\sum_{s_{-i}}p(s_{-i}\mid s_i)u_i(s_i,s_{-i})$, enquanto desviar para $s_i'$ fornece $\sum_{s_{-i}}p(s_{-i}\mid s_i)u_i(s_i',s_{-i})$. Multiplicar a desigualdade pela marginal positiva $\Pr(s_i)$ elimina o denominador e fornece a restrição linear de obediência. Todo equilíbrio de Nash é um equilíbrio correlacionado ao tomar $p$ como o produto das estratégias mistas de equilíbrio.

## Exemplo resolvido

No jogo do tipo galinha
$$\begin{pmatrix}(0,0)&(1,2)\\(2,1)&(0,0)\end{pmatrix}$$
um mediador recomenda os dois perfis assimétricos $(R_1,C_2)$ e $(R_2,C_1)$ cada um com probabilidade de 50 por cento, e recomenda $(R_1,C_1)$ e $(R_2,C_2)$ com probabilidade zero. Se o jogador 1 recebe a recomendação $R_1$, o jogador 2 deve estar jogando $C_2$ com probabilidade 1, então obedecer fornece 1, enquanto desviar para $R_2$ fornece 2; isso viola a obediência, logo essa distribuição não é um equilíbrio correlacionado. Misturar alguma probabilidade nos perfis simétricos pode restaurar a obediência e elevar os pagamentos de ambos os jogadores acima do resultado de Nash puro.

## Contraexemplo

Uma distribuição que fornece pagamentos esperados altos não precisa satisfazer a obediência. No jogo de coordenação
$$\begin{pmatrix}(4,4)&(0,0)\\(0,0)&(1,1)\end{pmatrix}$$
suponha que o mediador recomende $(R_1,C_1)$ e $(R_2,C_2)$ com probabilidades 0,1 e 0,9. Se o jogador 1 recebe a recomendação $R_1$, o jogador 2 está certamente em $C_1$, então obedecer dá 4 e desviar dá 0: a obediência vale. Se, em vez disso, o mediador recomendar $(R_1,C_2)$ e $(R_2,C_1)$ com a mesma frequência, cada jogador inferiria a ação errada e desviaria, de modo que a distribuição falha nas restrições de obediência, ainda que seja uma distribuição de probabilidade válida.

### Erro comum

Os estudantes muitas vezes verificam apenas que os pagamentos esperados são atraentes ou que as marginais parecem razoáveis, sem condicionar a cada recomendação individual. A obediência deve valer para toda ação recomendada que um jogador pode receber, e é por isso que as restrições lineares multiplicam $p(s_i,s_{-i})$ pelas diferenças de pagamento.

## Conceitos relacionados

Esta aula se baseia no teorema da existência de Nash para jogos finitos e na forma padrão de programação linear.
