# Probabilidade neutra ao risco e precificação por martingal

A precificação neutra ao risco desconta os pagamentos esperados sob uma medida de probabilidade escolhida de modo que todo preço negociado dividido pelo numerário seja um martingal. Essa medida não é uma previsão das probabilidades do mundo real; é um instrumento de precificação sem arbitragem que existe quando não há arbitragem e é única quando o mercado é completo.

## Probabilidade neutra ao risco e precificação por martingal: definição e hipóteses

Seja $\mathbb{P}$ a medida de probabilidade física e $\mathbb{Q}$ uma medida de probabilidade neutra ao risco equivalente a $\mathbb{P}$ no mesmo espaço de estados. Em um modelo discreto de um período com retorno bruto livre de risco $1+r>0$, $\mathbb{Q}$ satisfaz a condição de martingal
$$\frac{S_0}{1}=\mathbb{E}^{\mathbb{Q}}\left[\frac{S_1}{1+r}\right],$$
ou, equivalentemente, $\mathbb{E}^{\mathbb{Q}}[S_1]=S_0(1+r)$. De modo mais geral, o preço no instante zero de qualquer direito com pagamento $V_T$ é
$$V_0=\frac{1}{(1+r)^T}\mathbb{E}^{\mathbb{Q}}[V_T].$$
Para um direito digital que paga um real apenas no estado de alta, o preço é $q_{\uparrow}/(1+r)$, em que $q_{\uparrow}=\mathbb{Q}(\text{alta})$. A medida atribui probabilidade positiva a todo estado alcançável porque é equivalente à medida física e os preços de estado são estritamente positivos. Em um mercado completo de dois estados com estados da ação $S_u>S_0(1+r)>S_d$, a probabilidade é univocamente
$$q_{\uparrow}=\frac{S_0(1+r)-S_d}{S_u-S_d}.$$
Em um mercado incompleto podem existir muitas medidas neutras ao risco equivalentes, e nenhuma delas é selecionada apenas pela ausência de arbitragem. As fórmulas pressupõem mercados sem fricções, ausência de arbitragem, taxa livre de risco constante e conhecida e estratégias autofinanciadas.

## Probabilidade neutra ao risco e precificação por martingal: dedução e fórmulas centrais

A condição de martingal para a ação fornece uma equação linear na probabilidade de alta desconhecida $q$: $qS_u+(1-q)S_d=S_0(1+r)$. Resolvendo, obtém-se $q=(S_0(1+r)-S_d)/(S_u-S_d)$. Um direito geral pode ser replicado no mercado completo de dois estados por $\Delta$ ações e uma posição em título de renda fixa, e mostrou-se que seu custo é igual a $[qV_u+(1-q)V_d]/(1+r)$, que é exatamente a $\mathbb{Q}$-esperança do pagamento descontado. O argumento de ausência de arbitragem estende essa regra de precificação a todos os direitos: se o preço de mercado diferisse da $\mathbb{Q}$-esperança, negociar contra a carteira replicante produziria um lucro sem risco. Para um direito digital que paga uma unidade no estado de alta e zero no estado de baixa, $\mathbb{E}^{\mathbb{Q}}[V_1]=q\cdot 1+(1-q)\cdot 0=q$, de modo que o desconto fornece $q/(1+r)$. A mudança de numerário reescala os preços, mas preserva a propriedade de martingal sob a medida equivalente correspondente.

## Probabilidade neutra ao risco e precificação por martingal: exemplo resolvido e casos-limite

Considere uma ação com $S_0=100$, preço de alta em um passo igual a 120, preço de baixa igual a 90 e taxa livre de risco de 5 por cento. A probabilidade neutra ao risco é
$$q=\frac{100(1,05)-90}{120-90}=\frac{15}{30}=0,5.$$
Uma opção de compra com preço de exercício 100 tem pagamentos 20 e 0, logo seu preço neutro ao risco é
$$C_0=\frac{0,5(20)+0,5(0)}{1,05}=9,52\text{ reais}.$$
Um direito digital que paga um real no estado de alta custa $0,5/1,05=0,4762$ reais. Como verificação de consistência, o preço esperado da ação sob a medida neutra ao risco é
$$\mathbb{E}^{\mathbb{Q}}[S_1]=0,5(120)+0,5(90)=105,00\text{ reais}=100(1,05),$$
de modo que o preço descontado da ação é um martingal. No caso-limite em que o preço da ação é certo, $S_u=S_d$, o mercado é degenerado; quando $S_d<S_0(1+r)<S_u$, a probabilidade neutra ao risco está estritamente entre zero e um.

## Contraexemplo e armadilhas comuns

A afirmação de que as probabilidades neutras ao risco são as verdadeiras probabilidades dos movimentos futuros da ação é falsa. Suponha que a probabilidade física de alta seja 0,7, enquanto a probabilidade neutra ao risco de alta seja 0,5. O preço esperado físico da ação é
$$\mathbb{E}^{\mathbb{P}}[S_1]=0,7(120)+0,3(90)=111,00\text{ reais},$$
o que corresponde a um retorno esperado físico de 11 por cento, em vez da taxa livre de risco de 5 por cento. A precificação neutra ao risco substitui $\mathbb{P}$ por $\mathbb{Q}$ e desconta à taxa livre de risco, de modo que as duas medidas respondem a perguntas diferentes e ambas são consistentes com os mesmos estados da ação.

### Erro comum

Um erro comum é descontar um direito usando o retorno esperado físico do ativo subjacente em vez da taxa livre de risco, ou tratar a probabilidade neutra ao risco como uma previsão que pode ser comparada diretamente com frequências históricas. Outro erro é supor que uma medida neutra ao risco é sempre única: a unicidade exige completude do mercado, conforme o segundo teorema fundamental. Por fim, em um cenário de múltiplos períodos, a probabilidade neutra ao risco deve ser aplicada período a período com a convenção de capitalização correta, e não uma única vez ao pagamento final com um expoente arbitrário.

## Conceitos relacionados

Esta aula se baseia na replicação binomial de um passo e nos argumentos de ausência de arbitragem. Ela se conecta aos teoremas fundamentais da precificação de ativos, às árvores binomiais de múltiplos passos, ao teorema de Girsanov para mudança de medidas e à representação de preços de Black-Scholes como esperança neutra ao risco.
