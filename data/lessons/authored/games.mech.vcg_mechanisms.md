# Mecanismos de Vickrey-Clarke-Groves

O mecanismo de Vickrey-Clarke-Groves (VCG) generaliza o leilão de segundo preço para alocações com múltiplos licitantes, itens ou projetos públicos. Ele escolhe a alocação que maximiza o bem-estar total declarado e cobra de cada agente a externalidade que sua presença impõe aos demais. O VCG é à prova de estratégia e escolhe alocações eficientes, embora os pagamentos possam ter limitações de equilíbrio orçamentário.

## Alocação que maximiza o bem-estar

Suponha que dois licitantes recebam cada um um de dois itens. O licitante A valoriza o item 1 em $a_1$ e o item 2 em $a_2$, enquanto o licitante B valoriza o item 1 em $b_1$ e o item 2 em $b_2$. As duas atribuições possíveis têm bem-estar total
$$a_1+b_2\quad\text{e}\quad a_2+b_1,$$
de modo que o bem-estar eficiente é $\max(a_1+b_2,\ a_2+b_1)$. Por exemplo, com $a_1=40$, $a_2=15$, $b_1=20$ e $b_2=30$, as atribuições produzem 70 e 35, então A fica com o item 1 e B fica com o item 2, com bem-estar total 70. O mecanismo VCG escolhe uma alocação desse tipo independentemente da propriedade.

## Pagamentos VCG como externalidades

Cada licitante VCG paga a perda de bem-estar que sua presença impõe aos demais. Na atribuição de dois itens acima, se A recebe o item 1 e B recebe o item 2, então sem A o licitante B poderia ficar com o melhor dos dois itens, obtendo $\max(b_1,b_2)$. Com A presente, B fica com o item 2, que vale $b_2$. Portanto, o pagamento VCG de A é
$$p_A=\max(b_1,b_2)-b_2.$$
Por exemplo, com $b_1=20$ e $b_2=30$, o pagamento é $\max(20,30)-30=0$; se em vez disso $b_1=45$ e $b_2=30$, o pagamento é $45-30=15$. O pagamento depende apenas de como a presença de A altera o bem-estar de B, e não da própria declaração de A.

## Agentes pivô em projetos públicos

Para um projeto público com custo $C$, suponha que o agente $i$ valorize o projeto em $v_i$, enquanto todos os outros agentes juntos o valorizam em $s$. Se o projeto fracassa sem o agente $i$, mas é aprovado com o agente $i$, então o agente $i$ é pivô. Sem $i$, os demais obtêm excedente líquido zero; com $i$, o excedente líquido do projeto para os demais é $s-C$. O pagamento VCG do agente pivô é a externalidade resultante
$$p_i=C-s.$$
Por exemplo, com custo do projeto $C=200$, valor do agente $i$ $v_i=80$ e valor total dos demais $s=150$, o projeto é aprovado porque $80+150\ge200$, enquanto sem $i$ ele fracassaria porque $150<200$. O agente $i$ paga $200-150=50$, que é no máximo seu valor 80, de modo que participar com sinceridade vale a pena.

## Definição

Um mecanismo de Vickrey-Clarke-Groves para um conjunto de agentes $N$ com tipos declarados e um conjunto de resultados $Y$ consiste em uma regra de alocação
$$y^*(\hat\theta)=\arg\max_{y\in Y}\sum_{i\in N}v_i(y,\hat\theta_i)$$
e regras de pagamento $p_i(\hat\theta)=h_i(\hat\theta_{-i})-\sum_{j\ne i}v_j(y^*(\hat\theta),\hat\theta_j)$, em que $h_i$ é qualquer função independente da declaração do agente $i$. O pagamento de cada agente é igual à perda que ele impõe aos demais em relação ao bem-estar que os outros poderiam alcançar sem ele, a menos da constante arbitrária $h_i(\hat\theta_{-i})$. Declarar a verdade é uma estratégia dominante para todo agente.

## Dedução

A utilidade do agente $i$ quando o mecanismo implementa a alocação $y^*(\hat\theta)$ é $v_i(y^*(\hat\theta),\theta_i)-p_i(\hat\theta)$. Substituindo a regra de pagamento, obtém-se
$$u_i=v_i(y^*(\hat\theta),\theta_i)+\sum_{j\ne i}v_j(y^*(\hat\theta),\hat\theta_j)-h_i(\hat\theta_{-i}).$$
O último termo é independente da própria declaração do agente $i$, pois $h_i$ depende apenas das declarações dos demais. Os dois primeiros termos juntos igualam o bem-estar total declarado na alocação escolhida, que a regra de alocação VCG maximiza. Portanto, declarar o tipo verdadeiro $\hat\theta_i=\theta_i$ maximiza a utilidade do agente $i$ independentemente das declarações dos outros, o que estabelece a compatibilidade de incentivos em estratégia dominante. Para um único item, o pagamento se reduz ao maior lance concorrente; para um agente pivô de projeto público, reduz-se a $C-s$.

## Exemplo resolvido

Dois itens são atribuídos a dois licitantes. O licitante A declara valores $(60,10)$ e o licitante B declara $(20,40)$. A atribuição A-item 1 mais B-item 2 dá bem-estar total $60+40=100$; a troca dá $10+20=30$. Assim, A fica com o item 1 e B fica com o item 2. Sem A, a melhor opção de B seria o item 2, que vale 40, que é também o que B obtém com A, então o pagamento VCG de A é $40-40=0$. Se B tivesse declarado $(50,40)$, sem A B ficaria com o item 1, que vale 50, enquanto com A B fica com o item 2, que vale 40, então o pagamento de A seria $50-40=10$.

## Contraexemplo

Os pagamentos VCG não precisam equilibrar o orçamento. Em um cenário de projeto público com dois agentes que valorizam um projeto em 60 cada e custo do projeto 100, ambos são pivô se remover qualquer um torna o valor total $60<100$. O pagamento VCG de cada agente é $100-60=40$, então os pagamentos totais são 80, menos que o custo do projeto 100, gerando um déficit. Alternativamente, se o custo é 100 e os valores dos demais são tais que os pagamentos excedem os custos em outras configurações, o mecanismo pode gerar superávit. O VCG garante eficiência e veracidade, não equilíbrio orçamentário.

### Erro comum

Os estudantes às vezes cobram de cada licitante seu próprio valor ou a parcela do custo, em vez da externalidade sobre os demais. O pagamento VCG é o bem-estar que os outros perdem porque o licitante participa, e não o valor privado do licitante nem uma divisão proporcional do custo do projeto.

## Conceitos relacionados

Esta aula se baseia em Leilão de segundo preço de Vickrey e leilões ingleses ascendentes e em Jogos coalicionais com utilidade transferível. Ela fornece a base para a impossibilidade de comércio bilateral de Myerson-Satterthwaite.
