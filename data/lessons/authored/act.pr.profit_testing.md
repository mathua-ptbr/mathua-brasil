# Teste de lucro por fluxo de caixa e cotas patrimoniais

O teste de lucro projeta os fluxos de caixa de uma apólice de seguro ano a ano e mede a lucratividade após despesas, sinistros, aumentos de reserva e receita de investimento. A assinatura de lucro registra o lucro esperado ao final de cada ano de projeção, e descontá-la a uma taxa de desconto de risco fornece o valor presente do lucro. As cotas patrimoniais acompanham a acumulação de prêmios e receita de investimento atribuível às apólices ainda em vigor.

## Lucro anual a partir do rolamento da reserva

Em um projeto de lucro de um ano, a seguradora começa com reserva $V_0$, recebe prêmio bruto $G$, paga despesa $E$ e ganha juros à taxa $i$ sobre o fundo líquido. No final do ano, paga sinistros por morte $qB$ e deve constituir reserva final $V_1$ para os sobreviventes. O lucro anual é $({V_0+G-E})(1+i)-qB-(1-q)V_1$. Com $V_0=1{,}000$, $G=1{,}500$, $E=100$, $i=0.05$, $q=0.02$, $B=50{,}000$ e $V_1=1{,}100$, o fundo antes dos sinistros é $2{,}400(1.05)=2{,}520$; os sinistros por morte são $0.02(50{,}000)=1{,}000$ e a exigência de reserva é $0.98(1{,}100)=1{,}078$, deixando lucro de 442.

## Valor presente da assinatura de lucro

A assinatura de lucro lista o lucro esperado que emerge ao final de cada ano. Se uma projeção de três anos tem lucros $pr_1=500$, $pr_2=400$ e $pr_3=300$, e a taxa de desconto de risco é $i=0.06$, o valor presente da assinatura de lucro é $pr_1v+pr_2v^2+pr_3v^3$ com $v=1/1.06$. Numericamente, isso é $500/1.06+400/1.06^2+300/1.06^3=471.70+356.00+251.89=1{,}079.58$. O projeto é lucrativo a essa taxa de desconto porque o valor presente é positivo; alterar a taxa de desconto ou as premissas muda o valor e a taxa interna de retorno implícita.

## Rolamento da cota patrimonial por apólice sobrevivente

Uma cota patrimonial acompanha o montante acumulado por apólice sobrevivente a partir de prêmios e retornos de investimento menos despesas e sinistros. Começando com cota patrimonial $AS_0$ no início do ano, a cota patrimonial ao final do ano por sobrevivente é $AS_1=((AS_0+G-E)(1+i)-qB)/(1-q)$. Com $AS_0=100$, $G=150$, $E=10$, $i=0.05$, $q=0.02$ e $B=1{,}000$, o fundo após juros é $(240)(1.05)=252$, os sinistros por morte são $0.02(1{,}000)=20$, e dividir os 232 restantes por 0.98 dá $AS_1=236.73$. Comparar a cota patrimonial com a reserva ou o valor de resgate revela se a apólice está gerando superávit.

## Definição e notação

O lucro anual em um teste de lucro de um ano é $\Pi=({V_0+G-E})(1+i)-qB-(1-q)V_1$, onde $V_0$ e $V_1$ são as reservas inicial e final, $G$ é o prêmio bruto, $E$ é a despesa, $q$ é a probabilidade de morte em um ano, $B$ é o capital segurado por morte e $i$ é a taxa de juros auferida. A assinatura de lucro é a sequência de lucros anuais esperados, e seu valor presente é $\sum_{t\ge1}pr_t v_t$ aos fatores de desconto escolhidos. A cota patrimonial por sobrevivente após um ano é $AS_1=((AS_0+G-E)(1+i)-qB)/(1-q)$, exigindo $q<1$.

## Premissas e escopo

- Os fluxos de caixa ocorrem nos momentos declarados dentro de cada ano de projeção, com prêmio e despesas no início e sinistros e reserva no final.
- Os juros são creditados a uma taxa determinística $i$ sobre o fundo líquido, e a mortalidade segue probabilidades de um ano condicionadas à sobrevivência ao início do ano.
- O lucro é o lucro esperado sob a experiência assumida, não um resultado aleatório; a análise de sensibilidade varia as premissas separadamente.
- O denominador da cota patrimonial $1-q$ deve ser positivo, e todas as apólices da coorte são homogêneas em relação aos fluxos de caixa projetados.

## Dedução

No início do ano, a seguradora detém $V_0$, arrecada $G$ e paga $E$, restando $V_0+G-E$. Investir à taxa $i$ produz $({V_0+G-E})(1+i)$ ao final do ano antes dos sinistros e das transferências de reserva. Com probabilidade $q$, o segurado morre e a seguradora paga $B$, contribuindo com sinistros esperados $qB$; com probabilidade $1-q$, a apólice sobrevive e exige reserva $V_1$, contribuindo com $(1-q)V_1$. O lucro é o resíduo após subtrair ambas as saídas esperadas. Para a cota patrimonial, divida o mesmo resíduo por apólice pela probabilidade de sobrevivência $1-q$ para que seja expresso por apólice sobrevivente; isso corresponde a acumular um fundo apenas sobre os sobreviventes. O valor presente da assinatura de lucro desconta o lucro esperado de cada ano pelos fatores de desconto de risco.

## Exemplo resolvido

Projeto de um ano: $V_0=1{,}000$, $G=1{,}500$, $E=100$, $i=0.05$, $q=0.02$, $B=50{,}000$ e $V_1=1{,}100$. O fundo líquido é $2{,}400$ e cresce para $2{,}520$. Os sinistros esperados são $0.02(50{,}000)=1{,}000$, e a transferência de reserva esperada é $0.98(1{,}100)=1{,}078$. O lucro é $2{,}520-1{,}000-1{,}078=442$. Para a assinatura de lucro com $pr_1=500$, $pr_2=400$, $pr_3=300$ e $i=0.06$, $v=0.943396$ e o valor presente é $500v+400v^2+300v^3=471.70+356.00+251.89=1{,}079.58$. Para a cota patrimonial com $AS_0=100$, $G=150$, $E=10$, $i=0.05$, $q=0.02$ e $B=1{,}000$, o resultado é $(252-20)/0.98=236.73$.

## Contraexemplo

Usar uma única taxa de juros determinística e a mortalidade esperada em um teste de lucro ignora a variabilidade dos resultados, de modo que um valor presente esperado positivo não garante solvência em cenários adversos. Por exemplo, se a mortalidade é $q=0.02$ na projeção, mas uma epidemia a eleva para 0.10 enquanto a reserva e o prêmio são fixos, o lucro anual no exemplo cai em $0.08(50{,}000)=4{,}000$ para sinistros, mais a mudança na transferência de reserva, tornando o lucro de 442 profundamente negativo. Outro uso indevido é descontar os lucros à taxa de investimento auferida sobre os ativos; se os passivos são arriscados, a taxa de desconto de risco deve incluir uma margem de risco e não pode igualar a taxa de retorno dos ativos sem justificativa.

## Erro comum

Um erro comum é omitir a variação das reservas do lucro anual, contabilizando apenas prêmio menos sinistros e despesas. Isso ignora o passivo criado para as apólices sobreviventes e superestima o lucro inicial. Outro erro é dividir pela probabilidade de sobrevivência duas vezes no cálculo da cota patrimonial ou esquecer o denominador por completo; a cota patrimonial por sobrevivente exige dividir o fundo de superávit por $1-q$ após subtrair os sinistros. Por fim, o teste de lucro deve usar uma cronologia de fluxos de caixa consistente com o crédito de juros: multiplicar por $(1+i)$ após subtrair os sinistros subestima a receita de investimento sobre o fundo.

## Conceitos relacionados

Esta lição baseia-se em Prêmios brutos, despesas e carregamento de lucro e em Relações recursivas de reserva e montante líquido em risco. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
