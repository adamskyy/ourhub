# OurHub

Product specification · Draft 0.1

## Purpose

Two household members plan the next week together on Friday or Saturday. During the week, they use the same plan, shopping list, and chore list.

## First release

| ID | Area | Requirements |
| --- | --- | --- |
| H1 | Household | Give each member a separate account. Let both members view and change the same household data. Restrict access to household members. |
| M1 | Recipes | Let members add and edit recipes. Save the name, number of portions, ingredients, quantities, units, and short preparation instructions. Save calories, protein, carbohydrates, and fat per portion. |
| M2 | Meal plan | Show one row for each day from Monday to Sunday. For each meal, show the recipe, number of portions, and assigned cook. Let either member change the plan. |
| G1 | Shopping list | Generate a list from the weekly plan. Adjust ingredient quantities for the planned portions. Add regular products from a list that both members can edit. Combine quantities for the same product and unit. |
| G2 | Shopping changes | Let members add or remove items and change quantities. Let them mark an item as purchased or undo the purchase. When members generate the list again, keep manual changes and purchase status. |
| C1 | Chores | Show one-time and weekly chores. Let members create chores and assign them to either person. Let members change the due date or mark a chore complete. Changes to one occurrence must leave future occurrences unchanged. |
| C2 | Overdue chores | Show an open chore as overdue from midnight after its due date. Use the household’s time zone. Keep overdue chores visible in the next week. |
| L1 | Activity log | Show the most recent event first. Record meal plan changes, purchases, purchase reversals, and chore changes. Show who did what, which item changed, and when. Keep the original event after a reversal. |

## Portions and ingredient quantities

Recipe and planned meal portions must be positive and may have up to two decimal places. For example, two members can plan 1.75 portions if one wants a full portion and the other wants 0.75.

Ingredient quantities must be positive and may have up to three decimal places in the chosen unit, such as 0.125 kg of butter.

## Acceptance tests

| Test | Expected result |
| --- | --- |
| Plan two portions of a four-portion recipe that uses 300 g of rice. Add another meal that needs 100 g. | The shopping list shows 250 g of rice. |
| Member A adds coffee, marks it as purchased, and generates the list again. Member B checks the list and undoes the purchase. | Member B sees one coffee entry marked as purchased. After the reversal, the check mark disappears. The log shows both actions and both members’ display names. |
| Member A leaves a Saturday chore open. On Sunday, Member B moves it to Monday. | The chore shows as overdue before the change. It is due on Monday after the change. The next weekly occurrence stays on Saturday. |
