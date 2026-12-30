# Jogos de votação ponderada e índice de poder de Banzhaf

Jogos de votação ponderada modelam um comitê no qual cada jogador controla um número de votos e uma proposta é aprovada quando o peso total atinge uma cota. O poder não é proporcional ao peso porque apenas os votos decisivos importam. O índice de Banzhaf mede o poder de um jogador contando as coalizões nas quais o voto desse jogador muda o resultado de reprovação para aprovação.

## Coalizões decisivas e contagens brutas de Banzhaf

Em um jogo de votação ponderada com pesos $w_1,w_2,w_3$ e cota $q$, o jogador 1 é decisivo para uma coalizão $S$ dos demais jogadores quando
$$\sum_{j\in S}w_j<q\le\sum_{j\in S}w_j+w_1.$$
A contagem bruta de Banzhaf é o número de coalizões dos demais jogadores que satisfazem essa dupla desigualdade. Por exemplo, com pesos 4, 2, 2 e cota 5, as quatro coalizões dos jogadores 2 e 3 têm pesos 0, 2, 2, 4; adicionando o jogador 1 obtém-se 4, 6, 6, 8, e apenas as coalizões com somas 2, 2 e 4 ultrapassam a cota 5. O jogador 1 tem contagem bruta 3.

## Contagens decisivas totais e normalização

As contagens brutas de todos os jogadores somam um total $T$. Para pesos 4, 2, 2 e cota 5, o jogador 2 é decisivo apenas para a coalizão formada somente pelo jogador 1 ou quando adicionar o jogador 2 a coalizões dos demais ultrapassa a cota: as quatro coalizões dos jogadores 1 e 3 têm pesos 0, 4, 2, 6 e adicionando o jogador 2 obtém-se 2, 6, 4, 8, de modo que apenas a coalizão de peso 4 ultrapassa a cota, dando contagem bruta 1. Por simetria, o jogador 3 também tem contagem bruta 1, logo $T=3+1+1=5$. O índice de Banzhaf normalizado do jogador $i$ é sua contagem bruta dividida por $T$.

## Porcentagens de poder de Banzhaf

Expressar o índice normalizado como porcentagem dá
$$\text{BI}_i=\frac{100\cdot\text{raw}_i}{T}.$$
Para os pesos 4, 2, 2 com cota 5, a contagem bruta do jogador 1 é 3 e o total é $T=5$, então o jogador 1 tem índice 60 por cento, enquanto os jogadores 2 e 3 têm 20 por cento cada. As porcentagens somam 100 por cento por construção. Se for solicitado arredondamento, arredonde cada porcentagem para o inteiro mais próximo e declare explicitamente essa convenção de arredondamento.

## Definição

Um jogo de votação ponderada é um jogo simples sobre o conjunto de jogadores $N$ com pesos $w_i\ge0$ e cota $q>0$. Uma coalizão $S$ vence se $w(S)=\sum_{i\in S}w_i\ge q$ e perde caso contrário. O jogador $i$ é decisivo para a coalizão $S\subseteq N\setminus\{i\}$ se $w(S)<q\le w(S)+w_i$. A contagem bruta de Banzhaf é $\eta_i=\#\{S\subseteq N\setminus\{i\}:S\text{ é perdedora mas }S\cup\{i\}\text{ é vencedora}\}$, o total é $\eta=\sum_{j\in N}\eta_j$ e o índice de Banzhaf normalizado é $\beta_i=\eta_i/\eta$.

## Dedução

Fixe um jogador $i$ e enumere todas as $2^{n-1}$ coalizões dos demais jogadores. Uma coalizão contribui para $\eta_i$ exatamente quando seu peso está abaixo de $q$ e adicionar $w_i$ atinge ou ultrapassa $q$. Isso é equivalente a verificar se a mudança de voto do jogador $i$ altera o status de vitória da coalizão. O denominador $\eta$ normaliza as contagens brutas em frações que somam um, porque cada contagem bruta é não negativa e a soma inclui todos os jogadores. Em um jogo de três jogadores, a enumeração tem apenas quatro coalizões por jogador, o que torna as contagens brutas fáceis de calcular à mão.

## Exemplo resolvido

Considere pesos 5, 3, 2 e cota 6. Para o jogador 1, as coalizões dos jogadores 2 e 3 têm pesos 0, 3, 2, 5; adicionando 5 obtém-se 5, 8, 7, 10, então as coalizões com somas 3, 2 e 5 ultrapassam a cota e o jogador 1 tem contagem bruta 3. Para o jogador 2, as coalizões dos jogadores 1 e 3 têm pesos 0, 5, 2, 7; adicionando 3 obtém-se 3, 8, 5, 10, então apenas a coalizão de peso 5 ultrapassa a cota e o jogador 2 tem contagem bruta 1. Para o jogador 3, as coalizões dos jogadores 1 e 2 têm pesos 0, 5, 3, 8; adicionando 2 obtém-se 2, 7, 5, 10, então apenas a coalizão de peso 5 ultrapassa a cota e o jogador 3 tem contagem bruta 1. O total é $T=5$, então o índice do jogador 1 é $3/5=60$ por cento e os jogadores 2 e 3 têm 20 por cento cada.

## Contraexemplo

Os pesos podem superestimar o poder. No jogo com pesos 4, 2, 2 e cota 5, o jogador 1 tem peso 4 e os outros dois têm peso 2 cada. O índice de Banzhaf do jogador 1 é 60 por cento, enquanto sua fração de peso é $4/8=50$ por cento. Por outro lado, um jogador com peso substancial pode ter contagem bruta zero se seu peso nunca for necessário para ultrapassar a cota, por exemplo um jogador pequeno em um jogo no qual um jogador sozinho já ultrapassa a cota.

### Erro comum

Os estudantes às vezes calculam o poder de Banzhaf dividindo o peso de um jogador pelo peso total, ou contam uma coalizão na qual adicionar o jogador ainda não atinge a cota. O poder de Banzhaf conta apenas as mudanças decisivas em que a coalizão sem o jogador perde e com o jogador vence.

## Conceitos relacionados

Esta aula se baseia no valor de Shapley e nas contribuições marginais.
