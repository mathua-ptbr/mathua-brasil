# Jogos de sinalização e a educação de Spence

Os jogos de sinalização explicam como jogadores com informação privada se comunicam por meio de ações custosas. No modelo de mercado de trabalho de Spence, os trabalhadores escolhem a educação e as empresas pagam salários com base na educação observada. Quando a educação é mais custosa para os tipos de baixa produtividade do que para os de alta produtividade, um sinal custoso pode separar os tipos, ainda que a educação não aumente diretamente a produtividade.

## Custo de mimetização e condição de separação

Suponha que o tipo alto obtenha um prêmio salarial $w$ ao se separar e que o tipo baixo precisaria de $e$ unidades de educação a um custo $c$ por unidade para mimetizar. O ganho líquido do tipo baixo ao mimetizar é
$$w-ce.$$
Por exemplo, com prêmio salarial 50, educação de 4 unidades e custo do tipo baixo 12 por unidade, o ganho é $50-12(4)=2>0$, de modo que o tipo baixo mimetizaria e a separação falha. A separação exige que o ganho seja não positivo, isto é, $ce\ge w$. A condição de cruzamento único é que os tipos baixos tenham custo marginal de educação maior do que os tipos altos.

## Payoffs de separação líquidos do custo de educação

O payoff de separação do tipo alto é o salário de separação menos seu custo de educação,
$$u_H=w_H-c_H e.$$
Por exemplo, com $w_H=300$, $c_H=10$ e $e=6$, o payoff é $300-60=240$. Um equilíbrio separador exige ambas as restrições de incentivo: o tipo alto deve preferir separar-se a agrupar-se, e o tipo baixo deve preferir agrupar-se a mimetizar. Como o tipo alto tem custo de sinalização menor, a separação pode satisfazer ambas as restrições em um nível de educação caro demais para o tipo baixo.

## Educação mínima para separação crível

Quando o prêmio salarial é $w$ e o custo marginal do tipo baixo é $c$, o menor nível inteiro de educação que desencoraja a mimetização resolve $ce\ge w$, ou seja, $e_{\min}=\lceil w/c\rceil$. Por exemplo, com $w=84$ e $c=7$, o mínimo é $e=12$. Se o custo do tipo alto for menor, o mesmo $e$ é acessível para o tipo alto e a separação pode ser sustentada. O limiar exato é uma condição sobre o custo total, não sobre o salário isoladamente.

## Definição

Um jogo de sinalização tem um emissor com tipo privado $\theta\in\{H,L\}$ sorteado de uma distribuição a priori, um conjunto de mensagens $m\in M$ com custo de sinalização $c(\theta,m)$ e um receptor que observa $m$, atualiza as crenças pela regra de Bayes e escolhe uma ação. Um equilíbrio separador atribui mensagens diferentes a $H$ e $L$, um equilíbrio agrupador atribui a mesma mensagem aos dois tipos e um equilíbrio híbrido mistura. No modelo de dois tipos de Spence com educação $e$, os payoffs são $w(\theta,e)-c(\theta,e)$ para os trabalhadores e o valor da produção menos o salário para as empresas.

## Dedução

Em um equilíbrio separador em que o tipo alto escolhe $e_H$ e o tipo baixo escolhe $e_L$, cada tipo deve preferir a ação que lhe foi atribuída. O tipo baixo não mimetiza o tipo alto quando seu ganho $w_H-w_L-c_L(e_H)$ é no máximo zero, e o tipo alto não mimetiza o tipo baixo quando $w_H-w_L\ge c_H(e_L)-c_H(e_H)$. Com custos lineares $c_\theta(e)=c_\theta e$ e $e_L=0$, essas desigualdades se reduzem a $c_L e_H\ge w_H-w_L$ e $c_H e_H\le w_H-w_L$. Um $e_H$ separador existe exatamente quando $c_H\le c_L$, que é a condição de cruzamento único.

## Exemplo resolvido

Os tipos alto e baixo produzem, respectivamente, 300 e 120. A educação do tipo baixo custa 15 por unidade e a do tipo alto custa 6 por unidade. Se o tipo alto escolhe $e=14$ unidades enquanto o tipo baixo escolhe 0, o custo de mimetização do tipo baixo é $15(14)=210$, que excede o prêmio salarial $300-120=180$, de modo que o tipo baixo não mimetiza. O payoff de separação do tipo alto é $300-6(14)=216$, comparado com o salário de agrupamento 120 se o agrupamento fosse acreditado como sendo do tipo baixo. A separação é, portanto, consistente com ambos os incentivos.

## Contraexemplo

A sinalização falha quando a ordenação dos custos se inverte. Se os tipos baixos tivessem educação mais barata do que os tipos altos, então qualquer nível de educação que o tipo alto pudesse usar para se separar seria ainda mais barato para o tipo baixo mimetizar, de modo que a separação não poderia ser sustentada. Nesse caso, apenas equilíbrios agrupadores ou híbridos podem restar. A sinalização custosa exige uma diferença de custo ou de benefício correlacionada com o tipo privado.

### Erro comum

Os estudantes às vezes tratam o prêmio salarial como o benefício total da educação sem subtrair o custo da educação, ou aplicam a condição de separação ao custo do tipo alto em vez do custo do tipo baixo. Desencorajar a mimetização diz respeito ao custo do tipo baixo, enquanto a acessibilidade para o tipo alto usa o custo do tipo alto.

## Conceitos relacionados

Esta aula se baseia no equilíbrio de Nash bayesiano e em Jogos na forma extensiva e conjuntos de informação. Ela fornece a base para o equilíbrio bayesiano perfeito e a atualização de crenças.
