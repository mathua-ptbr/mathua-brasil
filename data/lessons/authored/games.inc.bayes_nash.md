# Equilíbrio de Nash bayesiano

Um equilíbrio de Nash bayesiano é um perfil de estratégias no qual a ação condicionada ao tipo de cada jogador maximiza o pagamento esperado dadas as crenças sobre os tipos e as estratégias dos oponentes. É a generalização natural do equilíbrio de Nash para informação incompleta. Limiares de melhor resposta e crenças de indiferença são as principais ferramentas para encontrar equilíbrios em jogos bayesianos pequenos.

## Melhor resposta a uma crença sobre os tipos

Suponha que a ação $A$ pague $A_X$ contra um oponente do tipo alto e $A_Y$ contra um oponente do tipo baixo, enquanto a ação $B$ pague $B_X$ e $B_Y$. Com crença $p$ por cento de que o oponente é do tipo alto, a ação $A$ é pelo menos tão boa quanto $B$ quando
$$p(A_X-B_X)+(1-p)(A_Y-B_Y)\ge0.$$
Se $A$ é melhor contra o tipo alto e $B$ é melhor contra o tipo baixo, o limiar de indiferença é
$$p^*=\frac{100(B_Y-A_Y)}{(A_X-B_X)+(B_Y-A_Y)}.$$
Por exemplo, com $A_X=150$, $A_Y=20$, $B_X=100$, $B_Y=80$, o limiar é $100(60)/(50+60)=54,55$ por cento. Acima dessa crença, $A$ é ótima.

## Pagamento de equilíbrio em uma crença de indiferença

Na crença de indiferença, ambas as ações produzem o mesmo pagamento esperado, e esse valor comum é o pagamento de equilíbrio quando a crença é interior. Usando os mesmos pagamentos e resolvendo para $p^*$, o pagamento esperado é
$$V= p^*A_X+(1-p^*)A_Y=p^*B_X+(1-p^*)B_Y.$$
Para os números anteriores, $p^*=60/110$, $V=(60/110)(150)+(50/110)(20)\approx 90,91$. No equilíbrio, os tipos do oponente devem de fato gerar a crença usada pelo jogador, de modo que a crença e o comportamento de mistura devem ser mutuamente consistentes.

## Pagamentos esperados ex ante entre os tipos

Um equilíbrio de Nash bayesiano atribui uma ação a cada tipo. Se o tipo alto ocorre com probabilidade $p$ por cento e os pagamentos de equilíbrio são $u_H$ e $u_L$, o pagamento esperado ex ante é
$$E[u]=\frac{p}{100}u_H+\left(1-\frac{p}{100}\right)u_L.$$
Por exemplo, com $p=30$ por cento, $u_H=120$ e $u_L=40$, o pagamento ex ante é $0,3(120)+0,7(40)=64$. Os pagamentos ex ante são úteis para avaliar mecanismos e bem-estar antes que os tipos se realizem.

## Definição

Um equilíbrio de Nash bayesiano puro é um perfil de estratégias condicionadas ao tipo $s^*=(s_i^*(\theta_i))_{i\in N}$ tal que, para todo jogador $i$, todo tipo $\theta_i$ com probabilidade positiva e toda ação alternativa $a_i\in A_i$,
$$E_{\theta_{-i}\mid\theta_i}\bigl[u_i(s_i^*(\theta_i),s_{-i}^*(\theta_{-i}),\theta)\bigr]\ge E_{\theta_{-i}\mid\theta_i}\bigl[u_i(a_i,s_{-i}^*(\theta_{-i}),\theta)\bigr].$$
Um equilíbrio de Nash bayesiano misto permite que cada tipo randomize e exige a mesma desigualdade para toda ação em seu suporte.

## Dedução

Para cada jogador e cada tipo, o pagamento esperado de uma ação é linear nas crenças sobre o tipo do oponente, de modo que a correspondência de melhor resposta só pode mudar onde duas ações produzem pagamento esperado igual. Igualando as duas expressões lineares e resolvendo para a crença percentual $p$, obtém-se a fórmula do limiar. Em um equilíbrio no qual ambas as ações são usadas pelo tipo de um jogador, a crença resultante deve tornar esse tipo indiferente; onde o jogador escolhe deterministicamente, a crença deve estar no lado correspondente do limiar. Combinando essas condições para todos os tipos, obtém-se o equilíbrio.

## Exemplo resolvido

Um jogador com duas ações enfrenta um oponente que é do tipo alto com probabilidade 40 por cento. Os pagamentos são $A_X=140$ e $A_Y=20$ para a ação $A$, contra $B_X=80$ e $B_Y=60$ para a ação $B$. Em $p=40$, a ação $A$ produz $0,4(140)+0,6(20)=68$ e a ação $B$ produz $0,4(80)+0,6(60)=68$, então o jogador é exatamente indiferente. O limiar de indiferença é 40 por cento porque ambas as ações produzem 68. Se a crença subisse para 50 por cento, a ação $A$ produziria 80 enquanto $B$ produziria 70, de modo que $A$ seria a única melhor resposta.

## Contraexemplo

Um perfil no qual cada tipo responde melhor contra a distribuição a priori, em vez de contra a estratégia de equilíbrio do oponente, não é um equilíbrio de Nash bayesiano. Suponha que o tipo alto do oponente escolha a ação 1 e o tipo baixo escolha a ação 2, de modo que, mesmo sem observar nada, a distribuição das ações ainda muda. Calcular a melhor resposta contra a distribuição a priori bruta dos tipos, em vez da distribuição de ações induzida, pode selecionar a ação errada e violar a condição de consistência mútua.

### Erro comum

Os estudantes frequentemente condicionam sobre a informação errada, por exemplo, fazendo a média sobre todos os tipos do oponente sem usar o próprio tipo do jogador ou ignorando como a estratégia do oponente mapeia tipos em ações. Sempre escreva o pagamento esperado interino condicionado ao tipo do jogador e use a estratégia de equilíbrio do oponente para mapear tipos em ações.

## Conceitos relacionados

Esta aula se baseia em jogos bayesianos e tipos privados. Ela fornece a base para Jogos de sinalização e educação de Spence, Menus de triagem e seleção adversa, Jogos globais e seleção de equilíbrio e Mecanismos diretos e o princípio da revelação.
