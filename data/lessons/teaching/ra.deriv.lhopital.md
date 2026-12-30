# Regra de L'Hôpital

**Regra de L'Hôpital:** para um quociente cujo numerador e denominador tendem ambos a zero ou ambos ao infinito, o limite do quociente é igual ao limite do quociente das derivadas, quando esse limite existe.

## O caso indeterminado

Quando um quociente tem numerador e denominador tendendo ambos a zero, a razão não é determinada apenas pelos dois limites e é chamada de forma indeterminada. A regra de L'Hôpital substitui a razão das funções pela razão de suas derivadas nas proximidades do ponto, porque as derivadas controlam a rapidez com que cada lado se aproxima de zero. Se a nova razão tiver um limite, esse limite é o limite do quociente original. A regra se aplica também à forma infinito sobre infinito, pela mesma comparação de taxas.

## Aplicação repetida

Quando a razão das derivadas é novamente indeterminada, a regra pode ser aplicada outra vez, desde que as funções permaneçam diferenciáveis e a nova razão tenha um limite. Aplicá-la duas vezes é o que resolve o limite de um menos o cosseno sobre o quadrado, porque uma aplicação ainda deixa zero sobre zero e a segunda deixa uma razão finita. Cada aplicação deve, ela própria, satisfazer as hipóteses; aplicar a regra cegamente quando a razão das derivadas não tem limite nada prova, mesmo que o limite original exista.

## Quando ela não ajuda

A regra de L'Hôpital é uma ferramenta suficiente, não necessária: a razão das derivadas pode não ter limite enquanto o quociente original tem, e então a regra é omissa. Ela também fornece a resposta errada se as hipóteses forem ignoradas, notadamente quando o denominador tem zeros acumulando-se no ponto, de modo que o quociente das derivadas oscila. A prática segura é confirmar que o limite da razão das derivadas existe antes de invocar a regra, e recorrer à expansão de Taylor ou a uma estimativa direta quando ele não existir.
