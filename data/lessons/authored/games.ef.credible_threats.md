# Compromisso, ameaças críveis e liderança de Stackelberg

O momento e o compromisso alteram os resultados estratégicos. Uma ameaça só é crível se cumpri-la for ótimo quando o evento ameaçado ocorre. Um jogador que age primeiro e pode se comprometer com uma ação antes que o rival responda torna-se um líder de Stackelberg e pode ganhar ao restringir sua própria flexibilidade futura. Ameaças críveis e compromissos, portanto, consistem em alterar os incentivos do seguidor, e não apenas em anunciar intenções.

## Liderança de Stackelberg com concorrência por quantidade

Duas empresas enfrentam demanda inversa $P=A-Q$ e custo marginal $c$. A seguidora escolhe a quantidade $q_2$ para maximizar $(A-q_1-q_2-c)q_2$, o que dá a melhor resposta $q_2=(A-c-q_1)/2$. A líder antecipa isso e maximiza $(A-q_1-q_2-c)q_1$, o que resulta em
$$q_1=\frac{A-c}{2},\qquad q_2=\frac{A-c}{4}.$$
Por exemplo, com $A=60$ e $c=4$, o intercepto residual é 56, então a seguidora produz $56/4=14$ e a líder produz 28. A produção total é 42, o preço é 18 e o lucro de cada empresa pode ser verificado diretamente a partir da demanda.

## Ameaças críveis e comparações de pagamentos

Uma ameaça de lutar é crível quando o jogador que ameaça prefere cumpri-la no nó em que ela seria executada. Se lutar gera pagamento $f$ e acomodar gera $a$, a ameaça é crível exatamente quando $f-a\ge0$. Por exemplo, $f=10$ e $a=8$ dão uma vantagem de 2, então a ameaça é crível. Se $f=8$ e $a=10$, a vantagem é $-2$, então um jogador racional acomoda e a ameaça deixa de ser crível.

## Dissuasão de entrada e custo de compromisso

Dissuadir a entrada pode exigir um investimento irrecuperável, como capacidade ou publicidade. Seja o lucro de monopólio $M$, o lucro de duopólio $D$ e o custo de compromisso $C$. O ganho líquido da dissuasão é
$$M-D-C.$$
Por exemplo, com $M=500$, $D=180$ e $C=120$, o ganho líquido é $500-180-120=200$, então a dissuasão é lucrativa. Se o custo de compromisso subisse para 350, o ganho líquido seria $-30$ e a incumbente preferiria acomodar a entrada.

## Definição

Um perfil de estratégias é sequencialmente racional em um conjunto de informação se a ação prescrita maximiza o pagamento de continuação do jogador que age, dadas as estratégias dos outros jogadores. Uma ameaça é crível se cumpri-la for sequencialmente racional quando o nó ameaçado é alcançado. Em um jogo de Stackelberg, o jogador 1 se compromete com uma estratégia $s_1$ primeiro e o jogador 2 observa $s_1$ antes de escolher $s_2$; a líder resolve $\max_{s_1}u_1(s_1,BR_2(s_1))$.

## Dedução

Para a concorrência por quantidade de Stackelberg, a melhor resposta do jogador 2 maximiza $q_2(A-q_1-q_2-c)$, uma quadrática côncava em $q_2$. Igualando sua derivada a zero, obtém-se $A-q_1-2q_2-c=0$, logo $q_2=(A-c-q_1)/2$. Substituindo no pagamento da líder, obtém-se $\pi_1(q_1)=q_1(A-c-q_1-(A-c-q_1)/2)=q_1(A-c-q_1)/2$. Esta é côncava em $q_1$ com derivada $(A-c-2q_1)/2$, então o máximo está em $q_1=(A-c)/2$. Substituindo de volta, obtém-se $q_2=(A-c)/4$.

## Exemplo resolvido

Suponha que a demanda inversa seja $P=100-Q$ e que cada empresa tenha custo marginal 20, então $A-c=80$. A líder de Stackelberg escolhe $q_1=40$ e a seguidora escolhe $q_2=20$. O preço de mercado é $100-60=40$. O lucro da líder é $(40-20)\cdot40=800$ e o lucro da seguidora é $(40-20)\cdot20=400$. Se, em vez disso, a incumbente pudesse dissuadir uma potencial entrante gastando 150 em capacidade, com lucro de monopólio 600 e lucro de duopólio 250, o ganho líquido da dissuasão seria $600-250-150=200>0$.

## Contraexemplo

Uma ameaça anunciada não é automaticamente crível. No jogo de entrada em que a incumbente ganha $f=100$ lutando e $a=150$ acomodando, lutar é estritamente pior no nó pós-entrada, então a ameaça de lutar não é crível, apesar de qualquer anúncio pré-entrada. Sem um dispositivo de compromisso, como um contrato ou um investimento irrecuperável em capacidade que altere $f$ ou $a$, a entrante racionalmente espera acomodação.

### Erro comum

Os estudantes às vezes substituem a função de reação da seguidora no pagamento da líder de forma incorreta, tratando a seguidora como um jogador simultâneo, ou equiparam uma ameaça anunciada a uma ação comprometida. A credibilidade exige verificar o nó de continuação após a entrada, e a liderança de Stackelberg exige otimizar sobre a melhor resposta da seguidora.

## Conceitos relacionados

Esta aula se baseia no equilíbrio de Nash perfeito em subjogos.
