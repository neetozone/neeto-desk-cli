package commands

import (
	"fmt"
	"net/url"

	"github.com/neetozone/neeto-cli-commons/v2/output"
	"github.com/spf13/cobra"
)

var ticketCommentsCmd = &cobra.Command{
	Use:   "comments",
	Short: "Manage ticket comments",
}

var validCommentTypes = map[string]bool{"reply": true, "note": true}

func validateCommentType(v string) error {
	if v == "" || validCommentTypes[v] {
		return nil
	}
	return fmt.Errorf("invalid comment-type %q: must be one of reply, note", v)
}

var ticketCommentsListCmd = &cobra.Command{
	Use:   "list <ticket-number>",
	Short: "List comments on a ticket",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		params := paginationParams(cmd)
		path := fmt.Sprintf("/tickets/%s/comments", url.PathEscape(args[0]))
		data, err := c.Get(path, params)
		if err != nil {
			return err
		}

		printList(data, "comments", []output.Breadcrumb{
			{Label: "Show", Command: fmt.Sprintf("neetodesk tickets comments show %s <comment-id>", args[0])},
		})
		return nil
	},
}

var ticketCommentsShowCmd = &cobra.Command{
	Use:   "show <ticket-number> <comment-id>",
	Short: "Show a comment on a ticket",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		path := fmt.Sprintf("/tickets/%s/comments/%s", url.PathEscape(args[0]), url.PathEscape(args[1]))
		data, err := c.Get(path, nil)
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

var ticketCommentsCreateCmd = &cobra.Command{
	Use:   "create <ticket-number>",
	Short: "Add a comment to a ticket",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		body := map[string]interface{}{}
		if v, _ := cmd.Flags().GetString("content"); v != "" {
			body["content"] = v
		}
		if v, _ := cmd.Flags().GetString("comment-type"); v != "" {
			if err := validateCommentType(v); err != nil {
				return err
			}
			body["comment_type"] = v
		}

		if v, _ := cmd.Flags().GetString("author-email"); v != "" {
			body["author_email"] = v
		}

		if v, _ := cmd.Flags().GetBool("send-email"); v {
			body["send_email"] = v
		}

		// Leaving cc out copies the ticket's Cc list onto a sent reply; an empty list copies nobody.
		if noCC, _ := cmd.Flags().GetBool("no-cc"); noCC {
			body["cc"] = []string{}
		} else if cc, _ := cmd.Flags().GetStringArray("cc"); len(cc) > 0 {
			body["cc"] = cc
		}

		attachments, err := attachmentSignedIDs(cmd, c)
		if err != nil {
			return err
		}
		if len(attachments) > 0 {
			body["attachments"] = attachments
		}

		path := fmt.Sprintf("/tickets/%s/comments", url.PathEscape(args[0]))
		data, err := c.Post(path, body)
		if err != nil {
			return err
		}

		printActionResult(data, nil)
		return nil
	},
}

func init() {
	addPaginationFlags(ticketCommentsListCmd)

	ticketCommentsCreateCmd.Flags().String("content", "", "Comment content (HTML)")
	ticketCommentsCreateCmd.Flags().String("comment-type", "reply", "Comment type: reply or note")
	ticketCommentsCreateCmd.Flags().String("author-email", "", "Author email (used with an API key; a signed-in session always writes as you)")
	ticketCommentsCreateCmd.Flags().Bool("send-email", false, "Send the reply as in NeetoDesk, with normal notifications and automation. Has no effect on a note")
	ticketCommentsCreateCmd.Flags().StringArray("cc", nil, "Copy these addresses and replace the ticket's Cc list (repeat for each address). Requires --send-email on a reply. A sent agent reply with neither Cc flag copies the ticket's existing list")
	ticketCommentsCreateCmd.Flags().Bool("no-cc", false, "Copy nobody and clear the ticket's saved Cc list for future replies. Requires --send-email on a reply; cannot be combined with --cc")
	ticketCommentsCreateCmd.MarkFlagsMutuallyExclusive("cc", "no-cc")
	addAttachFlag(ticketCommentsCreateCmd)
	_ = ticketCommentsCreateCmd.MarkFlagRequired("content")

	ticketCommentsCmd.AddCommand(ticketCommentsListCmd)
	ticketCommentsCmd.AddCommand(ticketCommentsShowCmd)
	ticketCommentsCmd.AddCommand(ticketCommentsCreateCmd)

	ticketsCmd.AddCommand(ticketCommentsCmd)
}
