# Taxas a termo implícitas e curva sem arbitragem

Uma taxa a termo é a taxa de juros fixada hoje para emprestar ou tomar emprestado em um intervalo futuro. A ausência de arbitragem liga as taxas a termo à curva à vista: investir até o vencimento mais longo deve produzir o mesmo crescimento que investir até uma data intermediária e renovar o investimento à taxa a termo travada.

## Taxas a termo implícitas e ausência de arbitragem: definição e hipóteses

Sejam $s_{t_1}$ e $s_{t_2}$ as taxas à vista efetivas anuais para os vencimentos $0\le t_1<t_2$, com ambas as taxas maiores que $-1$. A taxa a termo $f_{t_1,t_2}$ com capitalização anual para o intervalo $[t_1,t_2]$ é definida por
$$(1+s_{t_2})^{t_2}=(1+s_{t_1})^{t_1}(1+f_{t_1,t_2})^{t_2-t_1}.$$
Resolvendo, obtém-se
$$f_{t_1,t_2}=\left[\frac{(1+s_{t_2})^{t_2}}{(1+s_{t_1})^{t_1}}\right]^{1/(t_2-t_1)}-1.$$
O preço a termo sem arbitragem hoje, correspondente a um título de cupom zero que paga $F$ em $t_2$ e é adquirido em $t_1$, é $F(1+s_{t_1})^{t_1}/(1+s_{t_2})^{t_2}$. O cálculo pressupõe uma única curva livre de risco de crédito, ausência de custos de transação e ausência de arbitragem. O caso $t_1=t_2$ não está definido, pois o intervalo de investimento tem comprimento zero, e em uma curva plana $s_{t_1}=s_{t_2}=s$ toda taxa a termo é igual a $s$.

## Taxas a termo implícitas e ausência de arbitragem: dedução e fórmulas centrais

Considere duas estratégias de replicação ao longo de $[0,t_2]$. A primeira investe um real à taxa à vista de $t_2$ e cresce para $(1+s_{t_2})^{t_2}$. A segunda investe à taxa à vista de $t_1$ para alcançar $(1+s_{t_1})^{t_1}$ na data $t_1$ e, em seguida, contrata hoje a renovação desse montante à taxa $f_{t_1,t_2}$ pelos $t_2-t_1$ anos restantes. Seu montante final é $(1+s_{t_1})^{t_1}(1+f_{t_1,t_2})^{t_2-t_1}$. Se os dois montantes finais fossem diferentes, um investidor poderia tomar emprestado na estratégia mais barata e emprestar na mais cara, obtendo lucro sem risco; assim, a ausência de arbitragem força a igualdade. Reorganizando a igualdade, prova-se a fórmula da taxa a termo. Para $t_2=t_1+1$, ela se reduz a $(1+s_{t_1,t_1+1})=(1+s_{t_1+1})^{t_1+1}/(1+s_{t_1})^{t_1}$.

## Taxas a termo implícitas e ausência de arbitragem: exemplo resolvido e casos-limite

Suponha $s_1=4$ por cento e $s_2=5$ por cento com capitalização anual. A taxa a termo de um ano, daqui a um ano, é
$$f_{1,2}=\frac{(1,05)^2}{1,04}-1=0,0601\approx 6,01\text{ por cento}.$$
O preço a termo sem arbitragem hoje de um título de cupom zero que paga 100 reais no ano dois e é entregue no ano um é
$$F_0=\frac{100(1,04)}{(1,05)^2}=94,33\text{ reais}.$$
A taxa a termo supera a taxa à vista de dois anos porque a curva ascendente faz com que o intervalo posterior exija uma taxa mais alta. No caso-limite de uma curva plana a 5 por cento, a fórmula retorna exatamente 5 por cento para todo intervalo e, quando $t_1=0$, a taxa a termo é igual a $s_{t_2}$.

## Contraexemplo e armadilhas comuns

Substituir a média aritmética das duas taxas à vista, 4,5 por cento, pela taxa a termo é incorreto. A 4,5 por cento, a estratégia de renovação cresce para $100(1,04)(1,045)=108,68$ reais, enquanto o investimento à vista de dois anos cresce para $100(1,05)^2=110,25$ reais, deixando uma diferença de arbitragem sem risco de 1,57 reais por 100 investidos. Ambas as taxas à vista satisfazem as hipóteses da curva sem arbitragem, de modo que o exemplo refuta o atalho da média.

### Erro comum

Uma concepção equivocada frequente é que a taxa a termo é uma previsão das taxas à vista futuras. Ela é, na verdade, a taxa travada hoje pela ausência de arbitragem; as taxas à vista realizadas podem diferir, e a hipótese das expectativas é uma suposição comportamental adicional, não uma identidade. Outro erro é calcular uma taxa a termo em um intervalo ignorando o expoente $1/(t_2-t_1)$ quando o intervalo é maior que um ano.

## Conceitos relacionados

Esta aula se apoia em taxas à vista de cupom zero e no método de bootstrap. As taxas a termo alimentam diretamente os contratos a termo de taxa de juros, os swaps de taxa de juros, as notas de taxa flutuante, os preços a termo com custo de carregamento e a estrutura de curva a termo de Heath-Jarrow-Morton.
